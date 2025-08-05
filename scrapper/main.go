package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly"
)

type Track struct {
	Name string
	Link string
}


func createTrack(name, link string) (*Track, error) {
	if name != "" && link != "" {
		return &Track{Name: name, Link: link}, nil
	}
	return nil, fmt.Errorf("wrong name or link: \"%s\" and \"%s\"", name, link)
}

func getLinksFromSongGuru(search string, maxPages int) []*Track {

	allLinks := []*Track{}
	c := colly.NewCollector()

	
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := e.Attr("href")

		if strings.Contains(link, "/text/") {
			fmt.Printf("Text found: %q -> %s\n", e.Text, link)
			track, err := createTrack(e.Text, link)
			if err != nil {
				fmt.Println(err)
				return
			}
			allLinks = append(allLinks, track)
		}
	})

	for i := range maxPages {
		c.Visit(fmt.Sprintf("https://song.guru/search/%s/%d.html", search, i + 1))
	}
	return allLinks

}

func getSongLyrics(link string) (string, []string) {

	var filename string
	var lyrics []string
	
	c := colly.NewCollector()

	c.OnHTML("h1", func(e *colly.HTMLElement) {
		filename = strings.Split(e.Text, " | ")[0]
	})

	c.OnHTML("div.songtext", func(e *colly.HTMLElement) {
	var sb strings.Builder

	e.DOM.Contents().Each(func(i int, s *goquery.Selection) {
		switch goquery.NodeName(s) {
		case "#text":
			text := strings.TrimSpace(s.Text())
			if text != "" {
				sb.WriteString(text + "\n")
			}
		case "br":
			sb.WriteString("\n")
		}
	})

		lyrics = strings.Split(sb.String(), "\n")
	})
	c.OnError(func(_ *colly.Response, err error) {
		fmt.Println("Ошибка:", err)
	})
	c.Visit(link)

	return prepareFilename(filename), lyrics

}

func prepareFilename(filename string) string {
	//prepare filename
	toDelete := " <>?.,/|-[]★&*!@#$%^&*()=+"
	for _, elem := range toDelete {
		filename = strings.Replace(filename, string(elem), "_", -1)
	}
	return filename
	

} 
func downloadSong(path, link string) {
	filename, lyrics := getSongLyrics(link)

	file, err := os.OpenFile(fmt.Sprintf("%s/%s.txt", path, filename), os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	for _, str := range lyrics {
		// inserting
		_, err = file.Write([]byte(str + "\n"))
		if err != nil {
			panic(err)
		}
	}

	
}

func collectingLinksInCsv(filePath, search string, maxPages int) {
	tracks := getLinksFromSongGuru(search, maxPages)

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	for _, elem := range tracks {

		insertString := fmt.Sprintf("%s;https://song.guru%s\n", elem.Name, elem.Link)
		// inserting
		_, err = file.Write([]byte(insertString))
		if err != nil {
			panic(err)
		}
	}
}

func collectingSongsFromCsv(filePath, downloadDir string) {
	linksFile, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Cant create file %s\n", filePath)
	}
	defer linksFile.Close()

	scanner := bufio.NewScanner(linksFile)

	// 4 goroutines on thread
	maxGoroutines := runtime.GOMAXPROCS(0) * 4
	semaphore := make(chan struct{}, maxGoroutines)
	var wg sync.WaitGroup

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), ";")
		if len(line) != 2 {
			continue
		}
		wg.Add(1)
		semaphore <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-semaphore }()
			downloadSong(downloadDir, line[1])
		} ()
	}

	wg.Wait()
}

func main() {
	csvFilename := "yanixlinks.csv"
	maxPages := 7
	search := "yanix"
	downloadDir := "songs"

	collectingLinksInCsv(csvFilename, search, maxPages)
	err := os.MkdirAll(downloadDir, os.ModePerm)
	if err != nil {
		fmt.Println(err)
	}
	// downloading songs
	collectingSongsFromCsv(csvFilename, downloadDir)
}

