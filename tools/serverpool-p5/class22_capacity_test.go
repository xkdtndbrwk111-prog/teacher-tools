package main
import "testing"
func TestClass22HockeyCapacity(t *testing.T){for _,n:=range []int{2,20,22}{if !hockeySeats(n){t.Fatalf("valid hockey %d",n)}};for _,n:=range []int{1,21,23,24}{if hockeySeats(n){t.Fatalf("invalid hockey %d",n)}}}
