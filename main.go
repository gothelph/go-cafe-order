// A fictional cafe order; all money is stored as integer kopecks.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type product struct {
	code  string
	name  string
	price int
}

var menu = []product{
	{"tea", "Tea", 15000},
	{"coffee", "Coffee", 20000},
	{"sandwich", "Sandwich", 25000},
	{"muffin", "Muffin", 12000},
}

func money(kopecks int) string {
	return fmt.Sprintf("%d.%02d RUB", kopecks/100, kopecks%100)
}

func run() error {
	discount := flag.Int("discount", 0, "whole percentage discount (0..100)")
	flag.Parse()
	if *discount < 0 || *discount > 100 {
		return fmt.Errorf("discount must be 0..100")
	}
	if flag.NArg() == 0 {
		fmt.Println("Menu (fictional prices):")
		for _, item := range menu {
			fmt.Printf("  %-10s %s\n", item.code, money(item.price))
		}
		fmt.Println("Usage: cafe [-discount 10] tea:2 sandwich:1")
		return nil
	}
	quantities := make([]int, len(menu))
	for _, text := range flag.Args() {
		parts := strings.Split(text, ":")
		if len(parts) != 2 {
			return fmt.Errorf("invalid item %q; expected code:quantity", text)
		}
		quantity, err := strconv.Atoi(parts[1])
		if err != nil || quantity < 1 || quantity > 100 {
			return fmt.Errorf("quantity must be an integer from 1 to 100")
		}
		index := -1
		for i, item := range menu {
			if item.code == parts[0] {
				index = i
				break
			}
		}
		if index < 0 {
			return fmt.Errorf("unknown menu code %q", parts[0])
		}
		quantities[index] += quantity
		if quantities[index] > 100 {
			return fmt.Errorf("at most 100 of each product per order")
		}
	}
	subtotal := 0
	fmt.Println("Order:")
	for i, item := range menu {
		if quantities[i] == 0 {
			continue
		}
		line := quantities[i] * item.price
		subtotal += line
		fmt.Printf("%s x%d: %s\n", item.name, quantities[i], money(line))
	}
	// Round the discount to the nearest kopeck, with halves rounded up.
	discountPercent := *discount
	saving := (subtotal*discountPercent + 50) / 100
	fmt.Printf("Subtotal: %s\nDiscount (%d%%): %s\nTotal: %s\n", money(subtotal), *discount, money(saving), money(subtotal-saving))
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
