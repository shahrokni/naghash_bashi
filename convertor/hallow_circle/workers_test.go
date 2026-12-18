package hallowCircle

import (
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"naghash_bashi/config"
	"naghash_bashi/convertor"
	"naghash_bashi/svg"
)

type workerPolicy struct {
	name  string
	count func(pixels, cells, cpus int) int
}

var policies = []workerPolicy{
	{"sequential", func(_, _, _ int) int { return 1 }},
	{"fixed4", func(_, _, _ int) int { return 4 }},
	{"cpu", func(_, _, cpus int) int { return cpus }},
	{"log", func(pixels, _, _ int) int { return convertor.WorkerCount(pixels) }},
	{"sqrt", func(_, cells, _ int) int { return int(math.Ceil(math.Sqrt(float64(cells)))) }},
	{"linear", func(_, cells, _ int) int { return (cells + 1023) / 1024 }},
	{"hybrid", func(_, cells, cpus int) int { return min(cpus, (cells+1023)/1024) }},
}

// Run the real cell converter without grayscaling, SVG serialization or disk I/O.
// As in Convert, each bucket spans the full width and starts on a sampled row.
func renderBands(gray *image.Gray, sample int, p workerPolicy) (svg.SVG, error) {
	b := gray.Bounds()
	rows := (b.Dy() + sample - 1) / sample
	cols := (b.Dx() + sample - 1) / sample
	target := max(1, p.count(b.Dx()*b.Dy(), rows*cols, runtime.GOMAXPROCS(0)))
	step := max(sample, (b.Dy()/target/sample)*sample)
	if p.name == "sequential" {
		step = b.Dy()
	}
	n := (b.Dy() + step - 1) / step
	body := svg.SVG{
		Width: 100, Hight: 100,
		ViewBox:        svg.ViewBox{MinX: b.Min.X, MinY: b.Min.Y, Width: b.Dx(), Hight: b.Dy()},
		ElementBuckets: make([][]svg.SVGElement, n),
	}
	run := func(i int) error {
		y := b.Min.Y + i*step
		return processBucket(convertor.ProcessBucket{
			Id: i, Gray: gray, SvgBody: &body, Sampling: config.Sampling(sample),
			Bucket: convertor.Bucket{
				XFrom: b.Min.X, XTo: b.Max.X, YFrom: y, YTo: min(y+step, b.Max.Y),
			},
		})
	}
	if p.name == "sequential" {
		err := run(0)
		return body, err
	}
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Go(func() { errs[i] = run(i) })
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return body, err
		}
	}
	return body, nil
}

func setupCircle(tb testing.TB, sample int) {
	tb.Helper()
	tb.Chdir(tb.TempDir())
	yaml := fmt.Sprintf(`conversion:
  hallow-circle:
    svg: {size: {width: 100, height: 100}}
    sampling: %d
    stroke-width: 0.5
    max-radius: 4
    fill: true
    threshold: {light: 240, dark: 10}
`, sample)
	if err := os.WriteFile("config.yaml", []byte(yaml), 0600); err != nil {
		tb.Fatal(err)
	}
	if _, err := config.Load(); err != nil {
		tb.Fatal(err)
	}
}

func fixture(w, h int) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = uint8((i%w)*3 + (i/w)*7)
	}
	return img
}

func TestWorkerPolicySVG(t *testing.T) {
	// Include uneven edges for partial cells, as well as the benchmark sizes.
	for _, size := range []image.Point{{101, 79}, {128, 128}, {512, 512}} {
		for _, sample := range []int{4, 12} {
			t.Run(fmt.Sprintf("%dx%d/s%d", size.X, size.Y, sample), func(t *testing.T) {
				setupCircle(t, sample)
				checkPolicySVG(t, fixture(size.X, size.Y), sample)
			})
		}
	}
}

func checkPolicySVG(t *testing.T, img *image.Gray, sample int) {
	t.Helper()
	// Compare the serialized bytes with the actual file-producing entry point.
	if err := HallowCircleConvert(img); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("output/*/output.svg")
	if err != nil || len(files) != 1 {
		t.Fatalf("output: %v, %v", files, err)
	}
	want, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	gray := convertor.ToGrayScale(img)
	for _, p := range policies {
		t.Run(p.name, func(t *testing.T) {
			body, err := renderBands(gray, sample, p)
			if err != nil {
				t.Fatal(err)
			}
			got, err := svg.Export(&body)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Fatal("serialized SVG differs from Convert")
			}
		})
	}
}

func BenchmarkWorkerPolicies(b *testing.B) {
	setupCircle(b, 4)
	for _, side := range []int{128, 512} {
		gray := fixture(side, side)
		for _, sample := range []int{4, 12} {
			for _, p := range policies {
				b.Run(fmt.Sprintf("%d/s%d/%s", side, sample, p.name), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if _, err := renderBands(gray, sample, p); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}
