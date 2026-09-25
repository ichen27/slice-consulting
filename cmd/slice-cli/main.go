package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const usage = `ekb — command-line interface for Enterprise Knowledge Base System

Usage:
  ekb <command> [args]

Commands:
  search <query> [--scope <scope>]   Full-text search over .md files
  ls [path]                          List files at path
  read <path>                        Read a file
  write <path> [file|-]              Write a file (reads from stdin if no file or -)
  status <path>                      Get file lock status
  upload <path> <local-file>         Upload a binary file

Environment:
  EKB_URL        Base URL of the API server (default: http://localhost:8080)
  EKB_API_KEY    API key for authentication
`

type apiClient struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func newAPIClient() *apiClient {
	baseURL := os.Getenv("EKB_URL")
	if baseURL == "" {
		baseURL = os.Getenv("SLICE_URL")
	}
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	baseURL = strings.TrimRight(baseURL, "/")

	apiKey := os.Getenv("EKB_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("SLICE_API_KEY")
	}
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "error: EKB_API_KEY environment variable is required")
		os.Exit(1)
	}

	return &apiClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *apiClient) do(method, path string, body io.Reader, headers map[string]string) (*http.Response, error) {
	u := c.baseURL + path
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "ApiKey "+c.apiKey)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.http.Do(req)
}

func (c *apiClient) search(query, scope string) error {
	params := url.Values{}
	params.Set("q", query)
	if scope != "" {
		params.Set("scope", scope)
	}

	resp, err := c.do("GET", "/api/search?"+params.Encode(), nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("search failed (%d): %s", resp.StatusCode, body)
	}

	var results []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return err
	}

	if len(results) == 0 {
		fmt.Println("No results found.")
		return nil
	}

	for _, r := range results {
		fmt.Printf("Path:    %v\n", r["path"])
		fmt.Printf("Line:    %v\n", r["line"])
		fmt.Printf("Score:   %v\n", r["score"])
		fmt.Printf("Snippet: %v\n", r["snippet"])
		fmt.Println("---")
	}
	return nil
}

func (c *apiClient) listFiles(path string) error {
	if path == "" {
		path = "."
	}
	resp, err := c.do("GET", "/api/files/"+path, nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("list failed (%d): %s", resp.StatusCode, body)
	}

	var entries []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return err
	}

	for _, e := range entries {
		isDir, _ := e["is_dir"].(bool)
		prefix := "-"
		if isDir {
			prefix = "d"
		}
		fmt.Printf("%s %v\n", prefix, e["path"])
	}
	return nil
}

func (c *apiClient) readFile(path string) error {
	resp, err := c.do("GET", "/api/files/"+path, nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("read failed (%d): %s", resp.StatusCode, body)
	}

	_, err = io.Copy(os.Stdout, resp.Body)
	return err
}

func (c *apiClient) writeFile(path string, data []byte) error {
	resp, err := c.do("POST", "/api/files/"+path, bytes.NewReader(data), map[string]string{
		"Content-Type": "text/plain",
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		// Try PUT if POST returned conflict (file exists)
		if resp.StatusCode == http.StatusConflict {
			resp2, err2 := c.do("PUT", "/api/files/"+path, bytes.NewReader(data), map[string]string{
				"Content-Type": "text/plain",
			})
			if err2 != nil {
				return err2
			}
			defer resp2.Body.Close()
			if resp2.StatusCode != http.StatusOK {
				body2, _ := io.ReadAll(resp2.Body)
				return fmt.Errorf("write failed (%d): %s", resp2.StatusCode, body2)
			}
			fmt.Println("File updated.")
			return nil
		}
		return fmt.Errorf("write failed (%d): %s", resp.StatusCode, body)
	}

	fmt.Println("File written.")
	return nil
}

func (c *apiClient) fileStatus(path string) error {
	resp, err := c.do("GET", "/api/files/"+path+"/status", nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status failed (%d): %s", resp.StatusCode, body)
	}

	var status map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return err
	}

	fmt.Printf("Path:    %s\n", path)
	fmt.Printf("Locked:  %v\n", status["locked"])
	fmt.Printf("Clients: %v\n", status["clients"])
	return nil
}

func (c *apiClient) uploadFile(remotePath, localFile string) error {
	f, err := os.Open(localFile)
	if err != nil {
		return fmt.Errorf("open %s: %w", localFile, err)
	}
	defer f.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", filepath.Base(localFile))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, f); err != nil {
		return err
	}
	w.Close()

	resp, err := c.do("POST", "/api/files/"+remotePath+"/upload", &buf, map[string]string{
		"Content-Type": w.FormDataContentType(),
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed (%d): %s", resp.StatusCode, body)
	}

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	fmt.Printf("Uploaded: %s (ETag: %s)\n", result["path"], result["etag"])
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	if cmd == "help" || cmd == "--help" || cmd == "-h" {
		fmt.Print(usage)
		os.Exit(0)
	}

	client := newAPIClient()

	var err error
	switch cmd {
	case "search":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "usage: slice-cli search <query> [--scope <scope>]")
			os.Exit(1)
		}
		query := args[0]
		scope := ""
		for i := 1; i < len(args)-1; i++ {
			if args[i] == "--scope" {
				scope = args[i+1]
			}
		}
		err = client.search(query, scope)

	case "ls":
		path := ""
		if len(args) > 0 {
			path = args[0]
		}
		err = client.listFiles(path)

	case "read":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "usage: slice-cli read <path>")
			os.Exit(1)
		}
		err = client.readFile(args[0])

	case "write":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "usage: slice-cli write <path> [file|-]")
			os.Exit(1)
		}
		remotePath := args[0]
		var data []byte
		if len(args) >= 2 && args[1] != "-" {
			data, err = os.ReadFile(args[1])
			if err != nil {
				fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
				os.Exit(1)
			}
		} else {
			data, err = io.ReadAll(os.Stdin)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error reading stdin: %v\n", err)
				os.Exit(1)
			}
		}
		err = client.writeFile(remotePath, data)

	case "status":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "usage: slice-cli status <path>")
			os.Exit(1)
		}
		err = client.fileStatus(args[0])

	case "upload":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: slice-cli upload <remote-path> <local-file>")
			os.Exit(1)
		}
		err = client.uploadFile(args[0], args[1])

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", cmd, usage)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
