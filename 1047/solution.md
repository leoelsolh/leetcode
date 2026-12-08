# **Solution: Remove All Adjacent Duplicates In String**

Leetcode problem *1047*, removing all adjacent duplicates from a provided string. 

First, create the stack. I decided to go with a byte slice to avoid UTF-8 decoding when ranging over a string. So instead of going with for example `for _, r := range s { if ... == r }` its instead `if ... == s[i]` 

The length gaurd ensured the program doesnt index outside of range, which became an apparent problem for me when solving this leetcode question. But a simple gate like the one below did the trick. The `if` statement also ensures that we only pop the letters that are adjacent. Because initially I had a `if slices.Contains()` gaurd and, nested inside it, the top-of-stack check. Flawed approuch indeed, since this meant the code would disregard whether the letter was adjacent or not. 

### **Solution Code:**
```go
func removeDuplicates(s string) string {
	stack := []byte{}
	for i := range s {
		if len(stack) > 0 && stack[len(stack)-1] == s[i] {
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, s[i])
	}
	return string(stack)
}
```