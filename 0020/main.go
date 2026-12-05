package main

import "fmt"

func main() {
	fmt.Println(isValid("()"))   // true
	fmt.Println(isValid("(]"))   // false
	fmt.Println(isValid("([])")) // true
	fmt.Println(isValid("([)]")) // false
	fmt.Println(isValid("(("))   // false
	fmt.Println(isValid("]"))    // false
}

func isValid(s string) bool {
	if len(s)%2 != 0 {
		return false
	}

	// if string is valid, stack will not grow further than half of the total input.
	stack := make([]rune, 0, len(s)/2)
	pairs := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	for _, c := range s {
		_, ok := pairs[c]
		if ok { // if is a closer
			if len(stack) == 0 {
				return false
			}
			if stack[len(stack)-1] != pairs[c] {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, c)
		}
	}

	if len(stack) == 0 {
		return true
	}
	return false
}
