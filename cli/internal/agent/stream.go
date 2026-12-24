package agent

import (
	"bytes"
	"encoding/json"
)

// event is one line of the CLI's stream-json output, with only the fields we read.
type event struct {
	Type            string  `json:"type"`
	ParentToolUseID *string `json:"parent_tool_use_id"`
	Result          string  `json:"result"`
	IsError         bool    `json:"is_error"`
	TotalCostUSD    float64 `json:"total_cost_usd"`
	Usage           struct {
		InputTokens              int64 `json:"input_tokens"`
		CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
		CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
		OutputTokens             int64 `json:"output_tokens"`
	} `json:"usage"`
	Message struct {
		Content []struct {
			Type  string `json:"type"`
			Name  string `json:"name"`
			Input struct {
				Skill string `json:"skill"`
			} `json:"input"`
		} `json:"content"`
	} `json:"message"`
}

// stream is what one run's event stream held.
type stream struct {
	// reply is the final result event, nil when the stream had none.
	reply        *event
	toolsUsed    []string
	skillsLoaded []string
}

// readStream reads the stream-json output of a run: the final result and the tools the agent
// called. Lines that are not JSON are skipped. Calls made by a subagent are left out, since only
// the agent under test counts.
func readStream(stdout []byte) stream {
	var s stream
	for line := range bytes.SplitSeq(stdout, []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) != nil {
			continue
		}
		switch {
		case e.Type == "result":
			s.reply = &e
		case e.Type == "assistant" && e.ParentToolUseID == nil:
			for _, block := range e.Message.Content {
				if block.Type != "tool_use" {
					continue
				}
				s.toolsUsed = append(s.toolsUsed, block.Name)
				if block.Name == "Skill" {
					s.skillsLoaded = append(s.skillsLoaded, block.Input.Skill)
				}
			}
		}
	}
	return s
}
