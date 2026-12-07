package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/xseekio/xseek-cli/internal/api"
)

// printRaw writes the API's answer as sent: every field, null kept as null
// (unmeasured), so a field the API gains reaches an agent with no CLI release.
func printRaw(body []byte) {
	var out bytes.Buffer
	if json.Indent(&out, body, "", "  ") != nil {
		os.Stdout.Write(body)
		return
	}
	out.WriteByte('\n')
	os.Stdout.Write(out.Bytes())
}

type topicRow struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	ExcludeFromSov bool   `json:"excludeFromSov"`
	IsPriority     bool   `json:"isPriority"`
}

type topicsResponse struct {
	Data struct {
		Audiences []struct {
			ID     string     `json:"id"`
			Name   string     `json:"name"`
			Topics []topicRow `json:"topics"`
		} `json:"audiences"`
	} `json:"data"`
}

// ListTopics prints a website's audiences and their topics (subjects). A
// starred topic (isPriority) is one the customer put first: the next action
// plan gives it at least one action and lists its actions first.
func ListTopics(websiteID string) {
	client, err := api.NewClient()
	if err != nil {
		exitError(err.Error())
	}
	websiteID = resolveWebsiteID(client, websiteID)

	body, err := client.Get(fmt.Sprintf("/websites/%s/topics", websiteID), nil)
	if err != nil {
		exitError(err.Error())
	}
	if isJSON() {
		printRaw(body)
		return
	}

	var result topicsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		exitError(fmt.Sprintf("unexpected response: %s", err))
	}
	if len(result.Data.Audiences) == 0 {
		fmt.Println("No audiences or topics for this website.")
		return
	}
	for _, a := range result.Data.Audiences {
		fmt.Printf("%s\n", a.Name)
		for _, t := range a.Topics {
			mark := " "
			if t.IsPriority {
				mark = "★"
			}
			note := ""
			if t.ExcludeFromSov {
				note = "  (not in the score)"
			}
			fmt.Printf("  %s %s  %s%s\n", mark, t.ID, t.Name, note)
		}
	}
	fmt.Println("\n★ = priority subject. Change it with: xseek topics priority <website> <topicId> on|off")
}

// SetTopicPriority stars or unstars one topic. on: the next action plan gives
// it at least one action and puts its actions first, even when its score is
// already above the others'. Needs an API key with brand:write.
func SetTopicPriority(websiteID, topicID, value string) {
	var on bool
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "on", "true", "yes", "1":
		on = true
	case "off", "false", "no", "0":
		on = false
	default:
		exitError("the last argument must be on or off")
	}

	client, err := api.NewClient()
	if err != nil {
		exitError(err.Error())
	}
	websiteID = resolveWebsiteID(client, websiteID)

	var result struct {
		Success bool `json:"success"`
		Data    struct {
			Topic struct {
				TopicID    string `json:"topicId"`
				Name       string `json:"name"`
				IsPriority bool   `json:"isPriority"`
			} `json:"topic"`
		} `json:"data"`
	}
	err = client.PatchJSON(
		fmt.Sprintf("/websites/%s/topics/%s", websiteID, topicID),
		map[string]bool{"isPriority": on},
		&result,
	)
	if err != nil {
		exitError(err.Error())
	}
	if isJSON() {
		printJSON(result)
		return
	}
	if result.Data.Topic.IsPriority {
		fmt.Printf("★ %s is now a priority subject. The next action plan works on it first.\n", result.Data.Topic.Name)
	} else {
		fmt.Printf("%s is no longer a priority subject.\n", result.Data.Topic.Name)
	}
}

// PromptsVisibility prints, per tracked question, how often the engines named
// the brand and who they named instead, plus `losing`, `losingByTopic`,
// `priorityTopics` (the starred subjects, every question won or lost) and
// `idle`. JSON is the API's answer as sent; text is a short summary.
func PromptsVisibility(websiteID string, flags map[string]string) {
	client, err := api.NewClient()
	if err != nil {
		exitError(err.Error())
	}
	websiteID = resolveWebsiteID(client, websiteID)

	params := map[string]string{}
	for _, k := range []string{"days", "threshold"} {
		if v := flags[k]; v != "" {
			params[k] = v
		}
	}
	body, err := client.Get(fmt.Sprintf("/websites/%s/prompts/visibility", websiteID), params)
	if err != nil {
		exitError(err.Error())
	}
	if OutputFormat != "text" {
		printRaw(body)
		return
	}

	var v struct {
		Data struct {
			Days         int `json:"days"`
			Threshold    int `json:"threshold"`
			TotalPrompts int `json:"totalPrompts"`
			LosingCount  int `json:"losingCount"`
			Losing       []struct {
				Query       string `json:"query"`
				MentionRate *int   `json:"mentionRate"`
				Runs        int    `json:"runs"`
			} `json:"losing"`
			PriorityTopics []struct {
				Topic struct {
					Name string `json:"name"`
				} `json:"topic"`
				Count       int `json:"count"`
				LosingCount int `json:"losingCount"`
			} `json:"priorityTopics"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &v); err != nil {
		printRaw(body)
		return
	}
	d := v.Data
	fmt.Printf("%d questions, %d losing (below %d%%, last %d days)\n", d.TotalPrompts, d.LosingCount, d.Threshold, d.Days)
	for _, p := range d.PriorityTopics {
		fmt.Printf("  ★ %s: %d questions, %d losing\n", p.Topic.Name, p.Count, p.LosingCount)
	}
	for _, q := range d.Losing {
		rate := "·"
		if q.MentionRate != nil {
			rate = fmt.Sprintf("%d%%", *q.MentionRate)
		}
		fmt.Printf("  %5s of %3d  %s\n", rate, q.Runs, truncate(q.Query, 90))
	}
}
