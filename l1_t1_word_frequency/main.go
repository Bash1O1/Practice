package main

import (
	"bufio"
	"cmp"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

var topn = flag.Int("n", 10, "the count of words that appears most often")

type Pair struct {
	count int
	word  string
}

func newPair(count int, word string) Pair {
	return Pair{
		count: count,
		word:  word,
	}
}

func trimNonAlphaNumeric(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func main() {
	flag.Parse()
	if *topn == 0 {
		fmt.Println("Sorry n should be a positive integer!")
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Type your data Below")
	wordsCount := make(map[string]int)
	for scanner.Scan() {
		text := scanner.Text()
		text = strings.TrimSpace(text)
		words := strings.Split(text, " ")
		for _, word := range words {
			word = strings.ToLower(word)
			wordsCount[trimNonAlphaNumeric(word)] += 1
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Got an error while reading: %e", err)
		return
	}
	var listofWords []Pair
	fmt.Println()
	for word, count := range wordsCount {
		listofWords = append(listofWords, newPair(count, word))
	}
	slices.SortFunc(listofWords, func(a, b Pair) int {
		return cmp.Or(
			cmp.Compare(b.count, a.count),
			cmp.Compare(a.word, b.word),
		)
	})
	for i, pair := range listofWords {
		if *topn == i {
			break
		}
		fmt.Printf("%s %d\n", pair.word, pair.count)
	}

}
