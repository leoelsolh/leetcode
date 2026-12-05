# **Solution: Valid Parentheses**

Valid Parentheses is a problem in which a given string has to be validated. With *validated* meaning you need to ensure the format and order is correct, aswell as closing or opening brackets are not missing. And example of a valid parentheses string would be `"([])"` or `"(){}"` meanwhile a string like this; `"(]"` or this `"))"` is not considered a *valid parentheses* string.

Initially I was unsure of how to approuch this problem, debating wether to use a defined rexeg pattern or just go for a map of `pairs`. In the end, I went with the map, just because I tend to sway towards things im familiar with, and the comma ok idiom is a dear friend to me. 

There were, and *are* a lot of odd little details entangled. This is because I recently picked up a book called *Efficient Go* and have looked at problems differently since having started to read it. So dont mind the micro optimizations that only help in the case of large inputs or deep nesting input. Thats just me practicing.

There is a specific snippet i want to mention, is the pre-allocation of the slice capacity on the `make` line, where setting the capacity to `len(s)/2` means we are giving it half the space of all the input. This is because, only a valid input would give us half of its value as openers. So that means only half of the input would be stored in the stack at maximum. 

This actually proved inefficient when dealing with shallow nesting or small inputs, for example when the input is `"({[]})"`. Although, it did improve greatly the speed when the stack got real deep. With a test case input of 3,000 opening brackets followed by 3,000 closing ones (`strings.Repeat("(", 3000) + strings.Repeat(")", 3000)`), the pre-sizing of the slice saved about 17% of runtime, and cut the runtime memory by nearly two thirds, taking allocations from 10 to 1.

Anyway, enough blabbering, heres my solution.

### **Solution Code:**
```go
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
	stack := make([]rune, 0, len(s)/2)
	pairs := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}
	for _, c := range s {
		_, ok := pairs[c]
		if ok { 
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
```