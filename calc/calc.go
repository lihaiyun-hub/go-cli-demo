package calc

import "fmt"

func Add(x, y float64) (float64, error) { return x + y, nil }
func Sub(x, y float64) (float64, error) { return x - y, nil }
func Mul(x, y float64) (float64, error) { return x * y, nil }
func Div(x, y float64) (float64, error) {
    if y == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    return x / y, nil
}
