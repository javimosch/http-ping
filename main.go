package main
import ("fmt";"net/http";"os";"sort";"strconv";"strings";"time")
func main() {
	if len(os.Args) < 2 { fmt.Fprintln(os.Stderr,"Usage: http-ping <url> [count]"); os.Exit(1) }
	url := os.Args[1]
	n := 5
	if len(os.Args) > 2 { n, _ = strconv.Atoi(os.Args[2]) }
	var times []float64
	ok, fail := 0, 0
	for i := 0; i < n; i++ {
		start := time.Now()
		resp, err := http.Get(url)
		ms := float64(time.Since(start).Microseconds()) / 1000.0
		if err == nil { resp.Body.Close(); ok++; times = append(times, ms) } else { fail++ }
		if i < n-1 { time.Sleep(200 * time.Millisecond) }
	}
	sort.Float64s(times)
	var min, max, avg, p95 float64
	if len(times) > 0 { min = times[0]; max = times[len(times)-1]
		t := 0.0; for _, v := range times { t += v }; avg = t / float64(len(times))
		idx := int(float64(len(times)) * 0.95); if idx >= len(times) { idx = len(times)-1 }; p95 = times[idx]
	}
	fmt.Printf(`{"url":"%s","count":%d,"ok":%d,"fail":%d,"min_ms":%.1f,"max_ms":%.1f,"avg_ms":%.1f,"p95_ms":%.1f,"times":[%s]}`, url, n, ok, fail, min, max, avg, p95, strings.Trim(strings.Replace(fmt.Sprint(times), " ", ",", -1), "[]"))
	fmt.Println()
}
