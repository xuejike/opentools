// 差异聚类：将差异像素按连通域聚合为包围盒，
// 用于回答"差异集中在哪个区域"，作为运行时布局差异的近似信号。
package uitest

import "image"

// DiffCluster 一个差异连通域的包围盒与像素数
type DiffCluster struct {
	// 包围盒（图像坐标）
	Rect image.Rectangle
	// 连通域内差异像素数
	Pixels int
}

// Clusters 对差异掩码做 8 连通域聚类，返回像素数 >= minPixels 的包围盒。
// 结果按发现顺序（自上而下、自左而右）稳定排列。minPixels <= 0 时按 1 处理。
func (cr *ComparisonResult) Clusters(minPixels int) []DiffCluster {
	if minPixels <= 0 {
		minPixels = 1
	}
	w, h := cr.Width, cr.Height
	if w == 0 || h == 0 || len(cr.DiffMask) != w*h {
		return nil
	}

	visited := make([]bool, w*h)
	var clusters []DiffCluster
	stack := make([]int, 0, 1024)

	for start := 0; start < w*h; start++ {
		if cr.DiffMask[start] == 0 || visited[start] {
			continue
		}
		// 洪水填充一个连通域
		stack = append(stack[:0], start)
		visited[start] = true
		minX, minY := w, h
		maxX, maxY := -1, -1
		count := 0
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := p%w, p/w
			count++
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
			// 8 邻域
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					nx, ny := x+dx, y+dy
					if nx < 0 || nx >= w || ny < 0 || ny >= h {
						continue
					}
					np := ny*w + nx
					if cr.DiffMask[np] == 1 && !visited[np] {
						visited[np] = true
						stack = append(stack, np)
					}
				}
			}
		}
		if count >= minPixels {
			clusters = append(clusters, DiffCluster{
				Rect:   image.Rect(minX, minY, maxX+1, maxY+1),
				Pixels: count,
			})
		}
	}
	return clusters
}