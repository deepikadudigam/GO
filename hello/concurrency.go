package main()
import "fmt"
func f(n int) {
	for i := 0; i < n; i++ {
		fmt.println(i)
	}
}
func main() {
	go f(5)
	fmt.Println("called a goroutine")
	fmt.println("Press enter key to terminate...")
	fmt.Scanln()
}