package sorting

import (
	"image/color"
	"math/rand"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

func SetupSortingGUI() {
	nums := getNewArray(1200/7-2, 400)

	a := app.New()
	w := a.NewWindow("Sorting")

	objs := getContentFromArray(nums)
	w.SetContent(container.NewWithoutLayout(objs...))
	w.Resize(fyne.NewSize(1200, 700))

	go mergeSort(&nums, 0, len(nums), &w)
	w.ShowAndRun()
}

func getContentFromArray(nums []int) []fyne.CanvasObject {
	objects := []fyne.CanvasObject{}

	for idx, num := range nums {
		println(nums[idx], num)
		rect := canvas.NewRectangle(color.NRGBA{R: 30, G: 180, B: 100, A: 255})

		rect.Resize(fyne.NewSize(5, float32(num)))
		rect.Move(fyne.NewPos(float32(7*idx), 700-float32(num)))
		objects = append(objects, rect)
	}

	return objects
}

func getNewArray(n int, max int) []int {
	var array []int
	for _ = range n {
		array = append(array, int(rand.Float32()*float32(max)))
	}
	return array
}

func updateView(nums *[]int, w *fyne.Window) {
	fyne.Do(func() {
		(*w).SetContent(container.NewWithoutLayout(getContentFromArray(*nums)...))
	})

	time.Sleep(time.Millisecond * 20)
}

func bubbleSort(nums *[]int, w *fyne.Window) {
	n := len(*nums)

	for _ = range n {
		swapped := false

		for i := range n - 1 {
			x := (*nums)[i]
			y := (*nums)[i+1]
			if x > y {
				(*nums)[i] = y
				(*nums)[i+1] = x
				swapped = true
			}
		}

		if !swapped {
			return // Iterations complete
		}

		updateView(nums, w)
	}
}

func mergeSort(nums *[]int, l int, r int, w *fyne.Window) []int {
	n := r - l

	if n == 1 {
		return []int{(*nums)[l]}
	}

	mid := l + (r-l)/2

	left := mergeSort(nums, l, mid, w)

	for idx, num := range left {
		(*nums)[l+idx] = num
	}
	updateView(nums, w)

	right := mergeSort(nums, mid, r, w)

	for idx, num := range right {
		(*nums)[mid+idx] = num
	}
	updateView(nums, w)

	// Merge
	res := merge(left, right)

	for idx, num := range *res {
		(*nums)[l+idx] = num
	}
	updateView(nums, w)

	return *res
}

func merge(left []int, right []int) *[]int {
	var res []int
	l := 0
	r := 0
	for l < len(left) && r < len(right) {
		if left[l] <= right[r] {
			res = append(res, left[l])
			l += 1
		} else {
			res = append(res, right[r])
			r += 1
		}
	}
	for l < len(left) {
		res = append(res, left[l])
		l += 1
	}
	for r < len(right) {
		res = append(res, right[r])
		r += 1
	}
	return &res
}
