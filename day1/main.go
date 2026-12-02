package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	ids := make(map[int]int)

	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())

		if err != nil {
			panic(err)
		}

		if _, ok := ids[id]; !ok {
			ids[id] = 1
		} else {
			ids[id]++
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	type kv struct {
		k, v int
	}
	kvs := make([]kv, 0, len(ids))
	for id, c := range ids {
		kvs = append(kvs, kv{k: id, v: c})
	}

	sort.Slice(kvs, func(i, j int) bool {
		return kvs[i].v > kvs[j].v
	})

	fmt.Println(kvs[0].k * kvs[1].k * kvs[2].k)

	// answer 64195560

}
