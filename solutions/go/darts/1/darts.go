package darts

func Score(x, y float64) int {
	// panic("Please implement the Score function")
    distSq := x*x + y*y
    scorePoints := 0
    if distSq <= 1.0 {
        scorePoints = 10
    } else if distSq <= 25.0 {
        scorePoints = 5
    } else if distSq <= 100.0 {
        scorePoints = 1
    }
    return scorePoints
}