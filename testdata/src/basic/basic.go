package basic

import "fmt"

// unusedParam has an unused parameter
func unusedParam(used int, unused string) int { // want "unused is unused"
	return used * 2
}

// alwaysConstant always receives the same constant
func alwaysConstant(x int) int { // want "x always receives 42"
	return x + 1
}

// usedParam has all parameters used
func usedParam(a, b int) int {
	return a + b
}

// Test calls to trigger the analysis
func Test() {
	unusedParam(1, "hello")
	unusedParam(2, "world")

	alwaysConstant(42)
	alwaysConstant(42)
	alwaysConstant(42)
	alwaysConstant(42)

	usedParam(1, 2)
	usedParam(3, 4)
}

// exportedUnused is exported but has unused param
func ExportedUnused(used int, unused string) int {
	fmt.Println("exported function")
	return used
}
