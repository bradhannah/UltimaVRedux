package widgets

import "fmt"

// itemQuantitySuffix is the count shown in brackets after an item name.
func itemQuantitySuffix(quantity int) string {
	return fmt.Sprintf(" (%d)", quantity)
}

// itemQuantityTitle is the pane title of an item with a count, such as
// "Grapple (1)". Z-Stats and Use Item share it so the same item reads the same.
func itemQuantityTitle(name string, quantity int) string {
	return name + itemQuantitySuffix(quantity)
}
