package main
import "fmt"
func main() {
	name := "John"
	switch len(name) {
	case 1:
		fallthrough
	case 2:
		fallthrough
	case 3:
		fmt.Println(name, "is short")
	case 4:
		fallthrough	
	case 5:
		fmt.Println(name, "is short")				
	}
}