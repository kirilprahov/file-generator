package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

const path string = "output"

type Workers struct {
	WorkerId    int
	FileContent string
}

func main() {
	createFolder(path)
	files := createAndAppendFiles(10, path)
	w1 := workers(files, 1)
	w2 := workers(files, 2)

	for c := range fanIn(w1, w2) {
		fmt.Println(c)
	}
}

func workers(files <-chan string, workerId int) <-chan Workers {
	out := make(chan Workers)
	go func() {
		for file := range files {
			f, err := os.Open(file)
			if err != nil {
				log.Fatal(err)
			}
			defer f.Close()
			reader := csv.NewReader(f)
			text, err := reader.Read()
			if err != nil {
				log.Fatal(err)
			}
			out <- Workers{WorkerId: workerId, FileContent: text[0]}

		}
		close(out)
	}()
	return out
}

func getRandomNumber() int {
	return rand.Int()
}

func createFolder(path string) {
	err := os.Mkdir(path, 0777)
	if !os.IsExist(err) && err != nil {
		log.Fatal(err)
	}
}

func createAndAppendFiles(amount int, path string) chan string {
	out := make(chan string)

	go func() {
		for i := 0; i < amount; i++ {
			path := filepath.Join(path, "output"+strconv.Itoa(i)+".csv")
			f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				log.Fatal(err)
			}
			if _, err := f.WriteString(strconv.Itoa(getRandomNumber())); err != nil {
				log.Fatal(err)
			}
			if err := f.Close(); err != nil {
				log.Fatal(err)
			}
			out <- path
		}
		close(out)
	}()

	return out
}

func fanIn(workers ...<-chan Workers) <-chan string {
	out := make(chan string)

	var wg sync.WaitGroup
	wg.Add(len(workers))

	for _, c := range workers {
		go func(w <-chan Workers) {
			for w := range w {
				s := "WorkerId " + strconv.Itoa(w.WorkerId) + " fileContent " + w.FileContent
				out <- s
			}
			wg.Done()
		}(c)
	}
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
