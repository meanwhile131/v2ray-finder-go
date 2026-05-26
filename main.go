package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"fmt"

	"github.com/meanwhile131/xray-finder/internal/github/search"
)


func main() {
	token := os.Getenv("GITHUB_TOKEN");
	u, err := url.Parse("https://api.github.com/search/code")
	if err != nil {
		log.Fatal(err)
	}
	v := u.Query()
	v.Add("q", "vless://")
	u.RawQuery = v.Encode()

	client := &http.Client{}
	req, err := http.NewRequest("GET", u.String(), nil)
	if token != "" {
		req.Header.Add("Authorization", "Bearer " + token)
	}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Fatal(resp.Status)
	}

	var page search.Page
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&page)
	if err != nil {
		log.Fatal(err)
	}
	for _, result := range page.Items {
		u := "https://raw.githubusercontent.com/" + result.Repository.Full_Name + "/HEAD/" + result.Path
		resp, err := client.Get(u)
		if err != nil {
			log.Fatal(err)
		}
		log.Println(u)
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		re := regexp.MustCompile(`vless://.*\b`)
		for _, match := range re.FindAllString(string(body), -1) {
			_, err := url.Parse(match)
			if err != nil {
				log.Printf("Falied to parse %s", err)
				continue
			}
			fmt.Println(match)
		}
	}
}
