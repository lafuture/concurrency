package awesomeProject1

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

var mu sync.Mutex

func SingleHash(in, out chan interface{}) {
	for data := range in {
		str := fmt.Sprintf("%v", data)
		crc32Ch := make(chan string)
		md5Ch := make(chan string)

		go func() {
			crc32Ch <- DataSignerCrc32(str)
		}()

		go func() {
			mu.Lock()
			m := DataSignerMd5(str)
			mu.Unlock()
			md5Ch <- DataSignerCrc32(m)
		}()

		crc32v := <-crc32Ch
		md5v := <-md5Ch

		res := crc32v + "~" + md5v

		out <- res
	}
}

func MultiHash(in, out chan interface{}) {
	for data := range in {
		str := fmt.Sprintf("%v", data)
		res := make([]string, 6)
		var wg sync.WaitGroup
		for i := 0; i <= 5; i++ {
			a := i
			wg.Add(1)
			go func() {
				defer wg.Done()
				res[a] = DataSignerCrc32(strconv.Itoa(a) + str)
			}()
		}

		wg.Wait()

		out <- strings.Join(res, "")
	}
}

func CombineResults(in, out chan interface{}) {
	var results []string

	for data := range in {
		str := fmt.Sprintf("%v", data)
		results = append(results, str)
	}

	sort.Strings(results)

	out <- strings.Join(results, "_")
}

func ExecutePipeline(jobs ...job) {
	wg := sync.WaitGroup{}
	in := make(chan interface{})

	for _, j := range jobs {
		wg.Add(1)
		out := make(chan interface{})
		go func(j job, in, out chan interface{}) {
			defer wg.Done()
			defer close(out)
			j(in, out)
		}(j, in, out)
		in = out
	}

	wg.Wait()
}
