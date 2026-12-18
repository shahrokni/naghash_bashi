# Worker counts for circle conversion

For a 512×512 grayscale image sampled every 4 pixels, linear chunking
(about 1,024 cells per band) was fastest in this run. It was slower than the
current logarithmic rule at the same size with 12-pixel sampling and four
logical processors. Keep the current default for general use; a change aimed
at dense images should be measured on those images with the other converters
before switching the shared policy.

## Reproduce

From the repository root:

```sh
go test ./convertor/hallow_circle -run '^TestWorkerPolicySVG$' -cpu 1,4
go test ./convertor/hallow_circle -run '^$' -bench '^BenchmarkWorkerPolicies$' -benchmem -benchtime=100ms -count=3 -cpu 1,4
```

The timed work is the circle converter's real `processBucket`: sampling an
in-memory image and creating SVG elements. All policies use sampling-aligned
horizontal bands and retain their order. The reference test compares their
serialized SVG byte-for-byte with the file written by `HallowCircleConvert`
on both benchmark sizes and a 101×79 image with partial edge cells.
Grayscale conversion, logging, SVG serialization and file output are not
timed; these are not end-to-end speedup numbers.

`sequential` runs inline. Other policies use goroutines with the following
target band counts (rounded down to sample-aligned band heights, so a
remainder can add a final band):

- `fixed4`: four bands; `cpu`: GOMAXPROCS bands.
- `log`: the production `convertor.WorkerCount`, based on pixel count.
- `sqrt`: ceil(square root of the number of sampled cells).
- `linear`: one band per 1,024 sampled cells, rounded up.
- `hybrid`: the smaller of the linear and CPU targets.

## Sample measurements

Go 1.27.4, linux/amd64, AMD Ryzen 9 270. Each entry is the median **µs per
render** of three benchmark runs; P is GOMAXPROCS. Smaller numbers are better.
The image is a deterministic grayscale pattern; a photo with more or fewer
cells passing the threshold can allocate differently. Don't interpret small
differences as a win: some targets produce the same partition.

| Side | Sample | P | Sequential | Fixed4 | CPU | Log | Sqrt | Linear | Hybrid |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 128 | 4 | 1 | 144.7 | 134.9 | 129.3 | 129.4 | 156.1 | 133.8 | 140.6 |
| 128 | 4 | 4 | 133.8 | 86.2 | 83.9 | 84.7 | 74.3 | 133.3 | 138.6 |
| 128 | 12 | 1 | 31.5 | 33.7 | 29.8 | 30.8 | 37.6 | 31.1 | 29.9 |
| 128 | 12 | 4 | 31.8 | 24.7 | 23.9 | 25.7 | 24.8 | 33.4 | 32.8 |
| 512 | 4 | 1 | 3,874.1 | 3,447.5 | 3,497.2 | 3,778.8 | 3,201.9 | 2,766.8 | 4,076.2 |
| 512 | 4 | 4 | 4,067.9 | 2,182.8 | 2,186.7 | 2,270.7 | 1,258.6 | 1,245.6 | 2,160.6 |
| 512 | 12 | 1 | 588.9 | 487.5 | 559.6 | 556.1 | 584.2 | 516.3 | 554.0 |
| 512 | 12 | 4 | 563.7 | 260.7 | 239.2 | 244.7 | 249.2 | 346.2 | 322.9 |

512×512, sampling 4, P=4: memory allocated per render (not peak RSS)
and wall-clock speedup against inline sequential on the same workload:

| Policy | B/op | allocs/op | Speedup |
| --- | ---: | ---: | ---: |
| sequential | 10,645,043 | 32,799 | 1.00× |
| fixed4 | 10,268,110 | 32,865 | 1.86× |
| cpu | 10,268,120 | 32,865 | 1.86× |
| log | 10,268,115 | 32,865 | 1.79× |
| sqrt | 5,921,925 | 34,076 | 3.23× |
| linear | 5,674,136 | 33,002 | 3.27× |
| hybrid | 10,268,125 | 32,866 | 1.88× |
