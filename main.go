package main

import "fmt"

func main() {
    numbers := [3]int{1, 2, 3}
    
    // Используйте классический for для модификации
    for i := range numbers {
        numbers[i] *= 2
    }
    
    fmt.Println(numbers) // [2 4 6]
}