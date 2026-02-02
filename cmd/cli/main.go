package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const defaultBaseURL = "http://localhost:8080"

func main() {
	baseURL := getEnv("API_URL", defaultBaseURL)
	client := &http.Client{Timeout: 10 * time.Second}

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	var err error
	switch cmd {
	case "list", "ls":
		err = listTodos(client, baseURL, os.Args[2:])
	case "create", "add":
		err = createTodo(client, baseURL, os.Args[2:])
	case "get", "show":
		err = getTodo(client, baseURL, os.Args[2:])
	case "update":
		err = updateTodo(client, baseURL, os.Args[2:])
	case "delete", "rm":
		err = deleteTodo(client, baseURL, os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Todo CRUD CLI – manage todos via the API.

Usage:
  cli list [--completed=true|false]   List all todos (optional filter)
  cli create <title> [description]   Create a todo
  cli get <id>                       Get a todo by ID
  cli update <id> [options]          Update a todo
    Options: --title="..." --description="..." --completed=true|false
  cli delete <id>                    Delete a todo
  cli help                           Show this help

Environment:
  API_URL    Base URL of the API (default: http://localhost:8080)`)
}

func listTodos(client *http.Client, baseURL string, args []string) error {
	url := baseURL + "/todos"
	for i := 0; i < len(args); i++ {
		if args[i] == "--completed=true" || args[i] == "--completed=false" {
			url += "?completed="
			if args[i] == "--completed=true" {
				url += "true"
			} else {
				url += "false"
			}
			break
		}
	}

	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return printJSON(resp)
}

func createTodo(client *http.Client, baseURL string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("create requires at least a title: cli create <title> [description]")
	}
	title := args[0]
	description := ""
	if len(args) > 1 {
		description = args[1]
	}
	body := map[string]string{"title": title, "description": description}
	return doRequest(client, http.MethodPost, baseURL+"/todos", body, nil)
}

func getTodo(client *http.Client, baseURL string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("get requires an id: cli get <id>")
	}
	resp, err := client.Get(baseURL + "/todos/" + args[0])
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return printJSON(resp)
}

func updateTodo(client *http.Client, baseURL string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("update requires an id: cli update <id> [--title=...] [--description=...] [--completed=true|false]")
	}
	id := args[0]
	body := make(map[string]interface{})
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if len(arg) > 9 && arg[:9] == "--title=" {
			s := arg[9:]
			body["title"] = s
		} else if len(arg) > 16 && arg[:16] == "--description=" {
			body["description"] = arg[16:]
		} else if len(arg) > 12 && arg[:12] == "--completed=" {
			body["completed"] = arg[12:] == "true" || arg[12:] == "1"
		}
	}
	if len(body) == 0 {
		return fmt.Errorf("update requires at least one field: --title, --description, or --completed")
	}
	return doRequest(client, http.MethodPut, baseURL+"/todos/"+id, body, nil)
}

func deleteTodo(client *http.Client, baseURL string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("delete requires an id: cli delete <id>")
	}
	req, err := http.NewRequest(http.MethodDelete, baseURL+"/todos/"+args[0], nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return printJSON(resp)
}

func doRequest(client *http.Client, method, url string, body interface{}, out interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API returned %d: %s", resp.StatusCode, string(b))
	}
	if out == nil {
		return printJSON(resp)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func printJSON(resp *http.Response) error {
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, b, "", "  "); err != nil {
		fmt.Print(string(b))
		return nil
	}
	fmt.Println(pretty.String())
	return nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
