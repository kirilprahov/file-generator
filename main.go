package main

import (
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

const path string = "output"

func main() {
	createFolder(path)
	createAndAppendFiles(10, path)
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

func createAndAppendFiles(amount int, path string) {
	var wg sync.WaitGroup
	wg.Add(amount)

	for i := 0; i < amount; i++ {

		go func() {
			f, err := os.OpenFile(filepath.Join(path, "output"+strconv.Itoa(i)+".csv"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				log.Fatal(err)
			}
			if _, err := f.WriteString(strconv.Itoa(getRandomNumber())); err != nil {
				log.Fatal(err)
			}
			if err := f.Close(); err != nil {
				log.Fatal(err)
			}
			wg.Done()
		}()
	}

	wg.Wait()

}
