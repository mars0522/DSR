package generatesummary

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	// modelName = "openrouter/qwen/qwen3-32b"
	// modelName = "gpt-4.1-mini"
	// modelName = "gpt-4.1"
	modelName = "google/gemini-2.5-pro"
	// modelName = "google/gemini-2.5-flash"
	// modelName = "google/gemini-2.5-flash-lite"
	// modelName      = "gpt-4o"
	chunkCharLimit = 110000 // ~32K tokens
)

// Payload structures
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Payload struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Choice struct {
	Message Message `json:"message"`
}

type APIResponse struct {
	Choices []Choice `json:"choices"`
}

// Helper function to split large text into chunks
func chunkText(text string, maxChars int) []string {
	var chunks []string
	for i := 0; i < len(text); i += maxChars {
		end := i + maxChars
		if end > len(text) {
			end = len(text)
		}
		chunks = append(chunks, text[i:end])
	}
	return chunks
}

// Prompt template based on type
func getPrompt(inputText, promptType string) string {
	if promptType == "chunk_summary" {
		return GiveChunkPromt(inputText)
	}
	return GiveAggregatedSummPromt(inputText)
}

// Call the LLM API
func callSummaryAPI(inputText, promptType string, apiKey string, apiURL string, glid int64) (string, error) {
	prompt := getPrompt(inputText, promptType)
	fmt.Println("Prompt:", prompt)
	fileText := fmt.Sprintf("\n Input for Glid: %d \n\n %s", glid, prompt)
	_, err := WriteInFile("Input.txt", fileText)
	if err != nil {
		fmt.Println("Error writing prompt to file:", err)
	}
	payload := Payload{
		Model: modelName,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
	}

	data, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error: %s", string(body))
	}

	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return "", err
	}

	if len(apiResp.Choices) == 0 {
		return "", fmt.Errorf("no choices returned by API")
	}

	return apiResp.Choices[0].Message.Content, nil
}

func GenSum(InputText string, glid int64, apiKey string, apiURL string) (string, error) {
	chunks := chunkText(InputText, chunkCharLimit)
	fmt.Printf("[+] Total chunks: %d\n", len(chunks))

	var allSummaries []string
	var finalSummary string
	var err error

	for i, chunk := range chunks {
		fmt.Printf("[+] Processing chunk %d/%d...\n", i+1, len(chunks))
		summary, err := callSummaryAPI(chunk, "chunk_summary", apiKey, apiURL, glid)
		if err != nil {
			fmt.Printf("[!] Error in chunk %d: %v\n", i+1, err)
			continue
		}
		allSummaries = append(allSummaries, summary)
	}
	fmt.Println("Glid: ", glid)
	if len(chunks) > 1 {
		fmt.Println("[+] Generating final summary from intermediate summaries...")
		finalInput := strings.Join(allSummaries, "\n\n")
		fmt.Println("================================")
		fmt.Println("Glid:", glid)
		fmt.Println("Final Input: ", finalInput)
		fmt.Println("================================")

		finalSummary, err = callSummaryAPI(finalInput, "final_summary", apiKey, apiURL, glid)
		if err != nil {
			fmt.Printf("[!] Error in final summary: %v\n", err)
			return "", err
		}
	} else {
		finalSummary = allSummaries[0]
	}

	fmt.Printf("\n================ FINAL SUMMARY , Glid: %d ================\n", glid)
	fmt.Println(finalSummary)
	fmt.Println("=========================================================")
	return finalSummary, nil

}
