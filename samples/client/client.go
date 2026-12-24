// Package client holds the HTTP client samples.
package client

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3/client"
)

type Repo struct {
	Name  string `json:"name"`
	Stars int    `json:"stargazers_count"`
}

func Fetch(baseURL string) (Repo, error) {
	var repo Repo
	// region:client
	cc := client.New().
		SetBaseURL(baseURL). // https://api.github.com
		SetTimeout(5 * time.Second)

	resp, err := cc.Get("/repos/:owner/:repo", client.Config{
		PathParam: map[string]string{"owner": "gofiber", "repo": "fiber"},
		Header:    map[string]string{"Accept": "application/json"},
	})
	if err != nil {
		return repo, err
	}
	defer resp.Close() // hands the buffers back to the pool

	if resp.StatusCode() != 200 {
		return repo, fmt.Errorf("github said %s", resp.Status())
	}
	err = resp.JSON(&repo)
	return repo, err
	// endregion
}

func Send(url string) (int, error) {
	// region:post
	resp, err := client.Post(url, client.Config{
		Body:   map[string]string{"name": "Ada"}, // sent as JSON
		Header: map[string]string{"Authorization": "Bearer t0ken"},
	})
	// endregion
	if err != nil {
		return 0, err
	}
	defer resp.Close()
	return resp.StatusCode(), nil
}
