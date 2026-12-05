package middle

import (
	"math"
	"strings"
)

func resultingString(s string) string {
	queue := make([]rune, 0)
	for _, v := range s {
		if len(queue) == 0 {
			queue = append(queue, v)
			continue
		}

		a := float64(queue[len(queue)-1])
		b := float64(v)
		if math.Abs(a-b) == 1 || math.Abs(a-b) == 25 {
			queue = queue[:len(queue)-1]
			continue
		}
		queue = append(queue, v)
	}

	var sb strings.Builder
	for _, v := range queue {
		sb.WriteRune(v)
	}
	return sb.String()

}
