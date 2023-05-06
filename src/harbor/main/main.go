package main

import (
	"fmt"
	"net/url"
	"strings"
)

func main() {
	a := "cprod/fhl/prod/track"
	idx := strings.Index(a, "/")
	fmt.Println(a[idx+1:])
	t, _ := url.QueryUnescape("%252F")
	e, _ := url.QueryUnescape(t)
	fmt.Println(e)
}
