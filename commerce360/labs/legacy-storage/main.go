// Phase 0: Legacy File-Based Storage CLI (No DBMS).
// Usage:
//   go run . list
//   go run . search "Mountain"
//   go run . add 106 "Trek Marlin" Mountain 38000 4
//   go run . update-stock 101 12
//   go run . delete 102
//   go run . export-json
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const csvFile = "products.csv"

type Product struct {
	ID       int     `json:"product_id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

func loadProducts() ([]Product, error) {
	f, err := os.Open(csvFile)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}

	var products []Product
	for i, r := range rows {
		if i == 0 || len(r) < 5 {
			continue
		}
		id, _ := strconv.Atoi(r[0])
		price, _ := strconv.ParseFloat(r[3], 64)
		stock, _ := strconv.Atoi(r[4])
		products = append(products, Product{
			ID:       id,
			Name:     r[1],
			Category: r[2],
			Price:    price,
			Stock:    stock,
		})
	}
	return products, nil
}

func saveProducts(products []Product) error {
	// NOTE: Writing directly without locking or WAL risks corruption if two employees
	// edit simultaneously or if the process crashes mid-write — a key Phase 0 lesson!
	f, err := os.Create(csvFile)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write([]string{"product_id", "name", "category", "price", "stock"}); err != nil {
		return err
	}
	for _, p := range products {
		row := []string{
			strconv.Itoa(p.ID),
			p.Name,
			p.Category,
			fmt.Sprintf("%.0f", p.Price),
			strconv.Itoa(p.Stock),
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func printProducts(products []Product) {
	fmt.Printf("%-6s %-22s %-12s %-10s %-6s\n", "ID", "NAME", "CATEGORY", "PRICE(INR)", "STOCK")
	fmt.Println(strings.Repeat("-", 62))
	for _, p := range products {
		fmt.Printf("%-6d %-22s %-12s %-10.0f %-6d\n", p.ID, p.Name, p.Category, p.Price, p.Stock)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Commands: list | search <term> | add <id> <name> <cat> <price> <stock> | update-stock <id> <stock> | delete <id> | export-json")
		os.Exit(1)
	}

	products, err := loadProducts()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load %s: %v\n", csvFile, err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "list":
		printProducts(products)

	case "search":
		if len(os.Args) < 3 {
			fmt.Println("usage: search <term>")
			os.Exit(1)
		}
		term := strings.ToLower(os.Args[2])
		var matched []Product
		for _, p := range products {
			if strings.Contains(strings.ToLower(p.Name), term) || strings.Contains(strings.ToLower(p.Category), term) {
				matched = append(matched, p)
			}
		}
		printProducts(matched)

	case "add":
		if len(os.Args) < 7 {
			fmt.Println("usage: add <id> <name> <category> <price> <stock>")
			os.Exit(1)
		}
		id, _ := strconv.Atoi(os.Args[2])
		price, _ := strconv.ParseFloat(os.Args[5], 64)
		stock, _ := strconv.Atoi(os.Args[6])
		products = append(products, Product{ID: id, Name: os.Args[3], Category: os.Args[4], Price: price, Stock: stock})
		if err := saveProducts(products); err != nil {
			fmt.Fprintf(os.Stderr, "save error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Added product", id)

	case "update-stock":
		if len(os.Args) < 4 {
			fmt.Println("usage: update-stock <id> <stock>")
			os.Exit(1)
		}
		id, _ := strconv.Atoi(os.Args[2])
		stock, _ := strconv.Atoi(os.Args[3])
		found := false
		for i := range products {
			if products[i].ID == id {
				products[i].Stock = stock
				found = true
				break
			}
		}
		if !found {
			fmt.Println("Product not found:", id)
			os.Exit(1)
		}
		if err := saveProducts(products); err != nil {
			fmt.Fprintf(os.Stderr, "save error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Updated stock for", id)

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("usage: delete <id>")
			os.Exit(1)
		}
		id, _ := strconv.Atoi(os.Args[2])
		filtered := products[:0]
		for _, p := range products {
			if p.ID != id {
				filtered = append(filtered, p)
			}
		}
		if err := saveProducts(filtered); err != nil {
			fmt.Fprintf(os.Stderr, "save error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Deleted product", id)

	case "export-json":
		data, err := json.MarshalIndent(products, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "json error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))

	default:
		fmt.Println("Unknown command:", os.Args[1])
		os.Exit(1)
	}
}
