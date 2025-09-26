package codeforces

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

const apiURL = "https://codeforces.com/api/problemset.problems"

type Problem struct {
	ContestID int      `json:"contestId"`
	Index     string   `json:"index"`
	Name      string   `json:"name"`
	Rating    int      `json:"rating"`
	Tags      []string `json:"tags"`
}

type APIResult struct {
	Problems []Problem `json:"problems"`
}

type APIResponse struct {
	Status string    `json:"status"`
	Result APIResult `json:"result"`
}

func FetchProblems() ([]Problem, error) {
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to make request to Codeforces API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("codeforces API returned non-OK status: %s", resp.Status)
	}

	var apiResponse APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, fmt.Errorf("failed to decode API response: %w", err)
	}

	if apiResponse.Status != "OK" {
		return nil, fmt.Errorf("codeforces API status was not OK")
	}

	return apiResponse.Result.Problems, nil
}

func FilterAndSelectProblems(allProblems []Problem, minRating, maxRating int, tags []string, count int) ([]Problem, error) {
	var filteredProblems []Problem

	for _, p := range allProblems {
		if p.Rating == 0 {
			continue
		}
		if p.Rating < minRating || p.Rating > maxRating {
			continue
		}
		if len(tags) > 0 {
			problemTags := make(map[string]bool)
			for _, tag := range p.Tags {
				problemTags[strings.ToLower(tag)] = true
			}
			foundAllTags := true
			for _, requiredTag := range tags {
				if !problemTags[strings.ToLower(requiredTag)] {
					foundAllTags = false
					break
				}
			}
			if !foundAllTags {
				continue
			}
		}
		filteredProblems = append(filteredProblems, p)
	}

	if len(filteredProblems) == 0 {
		return nil, fmt.Errorf("no problems found with the specified criteria")
	}

	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(filteredProblems), func(i, j int) {
		filteredProblems[i], filteredProblems[j] = filteredProblems[j], filteredProblems[i]
	})

	if len(filteredProblems) < count {
		count = len(filteredProblems)
	}

	return filteredProblems[:count], nil
}
