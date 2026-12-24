//go:build go1.28

//golangcitest:args -Estaticcheck
package testdata

type inferredLit struct{ x, y int }

func inferredReturn() *inferredLit { return {1, 2} }

func inferredArg(l *inferredLit) int { return l.x + l.y }

func _() {
	var l *inferredLit = {1, 2}
	_ = inferredArg(l)
	_ = inferredArg({1, 2})
	_ = inferredReturn()

	if inferredArg({1, 2}) == inferredArg({1, 2}) { // want "SA4000: identical expressions on the left and right side of the '==' operator"
		return
	}
}
