package game

import "math"

type SizeProps struct{ width, height float64 }

func axis_penetration(ball_start, ball_length, target_start, target_length, relative_vel float64) (depth, elapsed float64) {
	if relative_vel == 0 {
		return 0, math.Inf(1)
	}

	if relative_vel > 0 {
		depth = ball_start + ball_length - target_start
	} else {
		depth = ball_start - target_start - target_length
	}
	return depth, depth / relative_vel
}

func is_overlapping(a *Position, a_size SizeProps, b *Position, b_size SizeProps) bool {
	return a.x < b.x+b_size.width && a.x+a_size.width > b.x &&
		a.y < b.y+b_size.height && a.y+a_size.height > b.y
}
