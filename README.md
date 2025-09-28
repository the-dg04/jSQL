# **JSQL - JSON SQL Query Tool**

JSQL is a simple, command-line utility written in Go that allows you to run SQL-like SELECT queries on JSON files. It's designed for developers who need a quick and easy way to inspect or filter data in JSON documents that are structured as an array of objects.

## **Features**

* **Query JSON with SQL:** Use familiar SQL syntax to query your data.  
* **Simple & Fast:** A single, lightweight, and fast binary with no runtime dependencies.  
* **Cross-Platform:** Can be compiled for Windows, macOS, and Linux.

## **Installation**

### **Prerequisites**

* You must have the **Go** programming language (version 1.18 or newer) installed on your system.

### **Building from Source**

1. Download the Code:  
   Save the Go source code for the tool as jsonsql.go.  
2. Install Dependencies:  
   Open your terminal and run the following command to download the required sqlparser library:  
   `go get github.com/xwb1989/sqlparser`

3. Build the Binary:  
   To compile the code into an executable file named jsql, run the following command in the same directory as jsonsql.go:  
   `go build -o jsql jsonsql.go`

   You should now have an executable file named jsql (or jsql.exe on Windows) in your directory.  
4. Make it Globally Accessible (Optional, Recommended):  
   To use jsql from any directory, move the executable to a location in your system's PATH.  
   * **For macOS and Linux:**  
     `sudo mv jsql /usr/local/bin/`

   * For Windows:  
     Create a folder (e.g., C:ProgramFilesGoTools) and add it to your system's Path environment variable. Then, move jsql.exe into that folder.

## **Usage**

Run the tool from your terminal. If you've made it globally accessible, you can omit the ./.

`jsql <path_to_json_file> "<sql_query>"`

### **Sample JSON Data**

To test the tool, create a file named products.json with the following content:

```json
[  
  {  
    "id": 101,  
    "name": "Laptop Pro",  
    "category": "Electronics",  
    "price": 1200.50,  
    "in_stock": true  
  },  
  {  
    "id": 102,  
    "name": "Wireless Mouse",  
    "category": "Electronics",  
    "price": 25.00,  
    "in_stock": true  
  },  
  {  
    "id": 201,  
    "name": "Go Programming Blueprints",  
    "category": "Books",  
    "price": 39.99,  
    "in_stock": true  
  },  
  {  
    "id": 202,  
    "name": "The Go Programming Language",  
    "category": "Books",  
    "price": 45.50,  
    "in_stock": false  
  },  
  {  
    "id": 301,  
    "name": "Coffee Mug",  
    "category": "Home Goods",  
    "price": 15.00,  
    "in_stock": true  
  }  
]
```

## **Examples**

#### **1. Find all products in the "Books" category**

`jsql products.json "SELECT id, name FROM products WHERE category = 'Books'"`

#### **2. Find all products that cost more than $40**

`jsql products.json "SELECT name, price FROM products WHERE price > 40"`

#### **3. Select all fields for a specific product**

`jsql products.json "SELECT * FROM products WHERE id = 101"`