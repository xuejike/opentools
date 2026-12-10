package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// 生成模拟的设计稿图像
func main() {
	// 创建输出目录
	designDir := filepath.Join("internal", "uitest", "testdata", "designs")
	if err := os.MkdirAll(designDir, 0755); err != nil {
		panic(err)
	}

	// 生成主面板亮色主题
	panelLight := createPanelDesign(true)
	saveImage(panelLight, filepath.Join(designDir, "panel_light.png"))

	// 生成主面板暗色主题
	panelDark := createPanelDesign(false)
	saveImage(panelDark, filepath.Join(designDir, "panel_dark.png"))

	println("设计稿已生成到:", designDir)
}

// 创建面板设计
func createPanelDesign(light bool) *image.RGBA {
	width, height := 680, 420
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 背景色
	var bgColor color.RGBA
	var textColor color.RGBA
	var accentColor color.RGBA

	if light {
		bgColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
		textColor = color.RGBA{R: 0, G: 0, B: 0, A: 255}
		accentColor = color.RGBA{R: 79, G: 124, B: 255, A: 255}
	} else {
		bgColor = color.RGBA{R: 30, G: 30, B: 30, A: 255}
		textColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
		accentColor = color.RGBA{R: 100, G: 149, B: 237, A: 255}
	}

	// 填充背景
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, bgColor)
		}
	}

	// 绘制搜索框区域（顶部）
	searchBoxHeight := 60
	for y := 0; y < searchBoxHeight; y++ {
		for x := 0; x < width; x++ {
			if y == 0 || y == searchBoxHeight-1 {
				img.Set(x, y, color.RGBA{R: 200, G: 200, B: 200, A: 255})
			}
		}
	}

	// 绘制搜索图标（圆形）
	iconCenterX, iconCenterY := 30, 30
	iconRadius := 12
	for y := iconCenterY - iconRadius; y <= iconCenterY+iconRadius; y++ {
		for x := iconCenterX - iconRadius; x <= iconCenterX+iconRadius; x++ {
			dx := x - iconCenterX
			dy := y - iconCenterY
			if dx*dx+dy*dy <= iconRadius*iconRadius {
				img.Set(x, y, textColor)
			}
		}
	}

	// 绘制结果列表区域
	listStartY := searchBoxHeight + 10
	listItemHeight := 50
	for i := 0; i < 6; i++ {
		itemY := listStartY + i*listItemHeight
		// 绘制列表项背景（交替颜色）
		for y := itemY; y < itemY+listItemHeight-2; y++ {
			for x := 10; x < width-10; x++ {
				if i%2 == 0 {
					if light {
						img.Set(x, y, color.RGBA{R: 245, G: 245, B: 245, A: 255})
					} else {
						img.Set(x, y, color.RGBA{R: 40, G: 40, B: 40, A: 255})
					}
				}
			}
		}

		// 绘制应用图标（小方块）
		iconX, iconY := 20, itemY+10
		iconSize := 30
		for y := iconY; y < iconY+iconSize; y++ {
			for x := iconX; x < iconX+iconSize; x++ {
				img.Set(x, y, accentColor)
			}
		}
	}

	// 绘制底部提示栏
	footerY := height - 40
	for y := footerY; y < height; y++ {
		for x := 0; x < width; x++ {
			if y == footerY {
				img.Set(x, y, color.RGBA{R: 200, G: 200, B: 200, A: 255})
			}
		}
	}

	return img
}

func saveImage(img image.Image, filename string) {
	file, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		panic(err)
	}
}
