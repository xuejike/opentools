package uitest

import (
	"image"
	"image/color"
	"testing"
)

// fillRect 在图像上填充纯色矩形
func fillRect(img *image.RGBA, r image.Rectangle, c color.Color) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

// TestClustersSeparated 两个分离的差异块应聚为两个包围盒
func TestClustersSeparated(t *testing.T) {
	img1 := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img2 := image.NewRGBA(image.Rect(0, 0, 100, 100))
	fillRect(img1, image.Rect(0, 0, 100, 100), color.White)
	fillRect(img2, image.Rect(0, 0, 100, 100), color.White)
	fillRect(img2, image.Rect(10, 10, 20, 20), color.Black)
	fillRect(img2, image.Rect(60, 70, 75, 85), color.Black)

	vc := NewVisualComparator(0.01)
	result, err := vc.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	clusters := result.Clusters(1)
	if len(clusters) != 2 {
		t.Fatalf("应聚为 2 个包围盒, 实际 %d", len(clusters))
	}
	if clusters[0].Rect != image.Rect(10, 10, 20, 20) || clusters[0].Pixels != 100 {
		t.Errorf("第一个聚类错误: %+v", clusters[0])
	}
	if clusters[1].Rect != image.Rect(60, 70, 75, 85) || clusters[1].Pixels != 225 {
		t.Errorf("第二个聚类错误: %+v", clusters[1])
	}
}

// TestClustersShiftedBlock 块偏移产生的 L 形差异应聚为一个连通域
func TestClustersShiftedBlock(t *testing.T) {
	img1 := image.NewRGBA(image.Rect(0, 0, 60, 60))
	img2 := image.NewRGBA(image.Rect(0, 0, 60, 60))
	fillRect(img1, image.Rect(0, 0, 60, 60), color.White)
	fillRect(img2, image.Rect(0, 0, 60, 60), color.White)
	fillRect(img1, image.Rect(10, 10, 20, 20), color.Black)
	fillRect(img2, image.Rect(13, 13, 23, 23), color.Black) // 偏移 3px

	vc := NewVisualComparator(0.01)
	result, err := vc.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	clusters := result.Clusters(1)
	if len(clusters) != 1 {
		t.Fatalf("偏移块应聚为 1 个连通域, 实际 %d", len(clusters))
	}
	if clusters[0].Rect != image.Rect(10, 10, 23, 23) {
		t.Errorf("包围盒应覆盖新旧位置: %+v", clusters[0].Rect)
	}
}

// TestClustersMinPixels 孤立噪点应被 minPixels 过滤
func TestClustersMinPixels(t *testing.T) {
	img1 := image.NewRGBA(image.Rect(0, 0, 50, 50))
	img2 := image.NewRGBA(image.Rect(0, 0, 50, 50))
	fillRect(img1, image.Rect(0, 0, 50, 50), color.White)
	fillRect(img2, image.Rect(0, 0, 50, 50), color.White)
	img2.Set(5, 5, color.Black)   // 孤立噪点
	img2.Set(40, 40, color.Black) // 孤立噪点
	fillRect(img2, image.Rect(20, 20, 25, 25), color.Black)

	vc := NewVisualComparator(0.01)
	result, err := vc.Compare(img1, img2)
	if err != nil {
		t.Fatalf("比较失败: %v", err)
	}
	clusters := result.Clusters(4)
	if len(clusters) != 1 {
		t.Fatalf("minPixels=4 应只保留大块, 实际 %d 个聚类", len(clusters))
	}
	if clusters[0].Rect != image.Rect(20, 20, 25, 25) {
		t.Errorf("保留的聚类错误: %+v", clusters[0])
	}
}