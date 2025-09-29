package main

import (
	"fmt"
	"myapp/internal"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("I don't understand what do you want :(")
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) != 4 {
			fmt.Println("Incorrect parameters")
			return
		}

		boolValue, err := strconv.ParseBool(os.Args[3])
		if err != nil {
			fmt.Println("Value must be 'true' or 'false' :)")
			return
		}

		item, err := internal.AddValue(os.Args[2], boolValue)
		if err != nil {
			fmt.Println("Failed to add value: ", err)
			return
		}
		
		fmt.Printf("Item %s added\n", item.Key)

	case "edit":
		if len(os.Args) != 4 {
			fmt.Println("Incorrect parameters")
			return
		}

		boolValue, err := strconv.ParseBool(os.Args[3])
		if err != nil {
			fmt.Println("Value must be 'true' or 'false' :)")
			return
		}

		item, err := internal.ChangeValue(os.Args[2], boolValue)
		if err != nil {
			fmt.Println("Failed to edit value: ", err)
			return
		}
		
		fmt.Printf("Item %s edited\n", item.Key)

	case "delete":
		if len(os.Args) != 3 {
			fmt.Println("Incorrect parameters")
			return
		}

		item, err := internal.DeleteValue(os.Args[2])
		if err != nil {
			fmt.Println("Failed to delete value: ", err)
			return
		}
		
		fmt.Printf("Item %s deleted\n", item.Key)

	case "list":
		if len(os.Args) != 2 {
			fmt.Println("Incorrect parameters")
			return
		}

		items, err := internal.GetAllItems()
		if err != nil {
			fmt.Println("Failed to show all items: ", err)
			return
		}

		if len(items) == 0 {
			fmt.Println("No items saved")
		}

		for _, item := range items {
			fmt.Printf("    %s: %t\n", item.Key, item.Value)
		}

	case "show":
		if len(os.Args) != 3 {
			fmt.Println("Incorrect parameters")
			return
		}

		item, err := internal.GetItem(os.Args[2])
		if err != nil {
			fmt.Println("Failed to show item: ", err)
			return
		}

		fmt.Printf("%s: %t\n", item.Key, item.Value)

	case "help":
    	fmt.Println("Commands: add, edit, delete, list, show")

	default:
    	fmt.Printf("Unknown command: %s. Try 'help'\n", os.Args[1])
	}
}
