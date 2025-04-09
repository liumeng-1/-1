package types

// Point 表示地图上的一个点
type Point struct {
	X int32
	Y int32
}

func (p Point) Distance(target Point) int32 {
	dx := p.X - target.X
    dy := p.Y - target.Y
    return dx*dx + dy*dy
}
