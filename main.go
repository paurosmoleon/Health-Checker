package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"text/tabwriter"
	"time"
)

func main() {
	start := time.Now()

	res, err := http.Head(os.Args[1])

	if err != nil {

		log.Fatalln(err)
		return
	}
	defer res.Body.Close()

	elapsed := time.Since(start)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)

	fmt.Fprintln(w, "STATUS\tLATENCY\tURL\tTIME")
	fmt.Fprintf(w, "%s\t%dms\t%s\t%s\n", res.Status, elapsed.Milliseconds(), os.Args[1], time.Now().Format(time.TimeOnly))

	w.Flush()
}
