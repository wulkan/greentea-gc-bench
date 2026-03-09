# Go Green Tea GC Benchmarks

Benchmarks for the blog post
[Go 1.26 Green Tea GC](https://blog.wulkan.xyz/blog/go-1-26-green-tea-gc),
exploring Go's new Green Tea garbage collector.

## Running the benchmarks

Run all benchmarks and save results to text files:

```sh
make bench
```

This runs four combinations — Green Tea GC vs the old GC, each with default and
controlled (`GOMAXPROCS=1`) settings. Results are saved to `*.txt` files.

Compare results using `benchstat`:

```sh
make compare
```

Clean up result files:

```sh
make clean
```
