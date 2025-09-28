package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"

	"github.com/xwb1989/sqlparser"
)

func main() {

	if len(os.Args) != 3 {
		fmt.Println("Usage: jsonsql <json_file> \"<sql_query>\"")
		fmt.Println("Example: jsonsql users.json \"SELECT id, name FROM users WHERE age > 30\"")
		os.Exit(1)
	}

	jsonFilePath := os.Args[1]
	query := os.Args[2]

	jsonData, err := ioutil.ReadFile(jsonFilePath)
	if err != nil {
		fmt.Printf("Error reading JSON file: %v\n", err)
		os.Exit(1)
	}

	var data []map[string]interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		fmt.Printf("Error parsing JSON data: %v\n", err)
		os.Exit(1)
	}

	stmt, err := sqlparser.Parse(query)
	if err != nil {
		fmt.Printf("Error parsing SQL query: %v\n", err)
		os.Exit(1)
	}

	selectStmt, ok := stmt.(*sqlparser.Select)
	if !ok {
		fmt.Println("Error: Only SELECT queries are supported.")
		os.Exit(1)
	}

	results, err := executeSelect(selectStmt, data)
	if err != nil {
		fmt.Printf("Error executing query: %v\n", err)
		os.Exit(1)
	}

	output, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		fmt.Printf("Error formatting output: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}

func executeSelect(stmt *sqlparser.Select, data []map[string]interface{}) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	for _, row := range data {

		passesWhere := true
		if stmt.Where != nil {
			var err error
			passesWhere, err = evaluateWhere(stmt.Where.Expr, row)
			if err != nil {
				return nil, fmt.Errorf("error in WHERE clause: %w", err)
			}
		}

		if passesWhere {

			resultRow := make(map[string]interface{})
			isSelectAll := false

			for _, expr := range stmt.SelectExprs {
				switch selExpr := expr.(type) {

				case *sqlparser.StarExpr:
					isSelectAll = true
					break

				case *sqlparser.AliasedExpr:
					colName := sqlparser.String(selExpr.Expr)
					if val, ok := row[colName]; ok {
						resultRow[colName] = val
					}
				}
			}

			if isSelectAll {

				for k, v := range row {
					resultRow[k] = v
				}
			}
			results = append(results, resultRow)
		}
	}

	return results, nil
}

func evaluateWhere(expr sqlparser.Expr, row map[string]interface{}) (bool, error) {
	switch e := expr.(type) {
	case *sqlparser.ComparisonExpr:

		colName, ok := e.Left.(*sqlparser.ColName)
		if !ok {
			return false, fmt.Errorf("unsupported WHERE clause structure: left side must be a column name")
		}

		var comparisonValue interface{}
		switch val := e.Right.(type) {
		case *sqlparser.SQLVal:

			strVal := string(val.Val)

			var f float64
			_, err := fmt.Sscanf(strVal, "%f", &f)
			if err == nil {
				comparisonValue = f
			} else {
				comparisonValue = strVal
			}
		default:
			return false, fmt.Errorf("unsupported WHERE clause value type")
		}

		rowValue, ok := row[colName.Name.String()]
		if !ok {
			return false, nil
		}

		rowFloat, rowIsFloat := rowValue.(float64)
		compFloat, compIsFloat := comparisonValue.(float64)

		if rowIsFloat && compIsFloat {
			switch e.Operator {
			case ">":
				return rowFloat > compFloat, nil
			case "<":
				return rowFloat < compFloat, nil
			case "=":
				return rowFloat == compFloat, nil
			case "!=":
				return rowFloat != compFloat, nil
			default:
				return false, fmt.Errorf("unsupported operator: %s", e.Operator)
			}
		}

		rowStr := fmt.Sprintf("%v", rowValue)
		compStr := fmt.Sprintf("%v", comparisonValue)
		switch e.Operator {
		case "=":
			return rowStr == compStr, nil
		case "!=":
			return rowStr != compStr, nil
		default:
			return false, fmt.Errorf("unsupported operator '%s' for string comparison", e.Operator)
		}

	default:
		return false, fmt.Errorf("unsupported WHERE clause expression type")
	}
}
