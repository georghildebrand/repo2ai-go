package repo2ai

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

var AIServices = map[string]string{
	"chatgpt": "https://chat.openai.com/",
	"claude":  "https://claude.ai/",
	"gemini":  "https://gemini.google.com/",
}

// ChatURL returns the AI chat URL for a service.
func ChatURL(service, prompt string) (string, error) {
	url, ok := AIServices[service]
	if !ok {
		return "", fmt.Errorf("unknown AI service: %s", service)
	}
	return url, nil
}

// OpenAIChat opens one or more supported AI chat services in a browser.
func OpenAIChat(services []string, prompt, browser string, verbose bool) bool {
	success := 0
	for _, service := range services {
		url, err := ChatURL(service, prompt)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Unknown AI service '%s', skipping\n", service)
			continue
		}
		if verbose {
			fmt.Fprintf(os.Stderr, "Opening %s at %s\n", service, url)
		}
		if err := openURL(url, browser); err != nil {
			fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", service, err)
			continue
		}
		success++
		ShowInstructions(service, prompt)
		if len(services) > 1 {
			time.Sleep(time.Second)
		}
	}
	return success > 0
}

// ShowInstructions prints paste instructions for the chosen chat service.
func ShowInstructions(service, prompt string) {
	names := map[string]string{"chatgpt": "ChatGPT", "claude": "Claude", "gemini": "Gemini"}
	name := names[service]
	if name == "" {
		name = service
	}
	fmt.Fprintf(os.Stderr, "\n📋 Instructions for %s:\n", name)
	fmt.Fprintln(os.Stderr, "1. New chat session opened in your browser")
	if prompt != "" {
		fmt.Fprintln(os.Stderr, "2. Repository content + prompt copied to clipboard")
		fmt.Fprintln(os.Stderr, "3. Paste everything with Ctrl+V (Cmd+V on Mac)")
		fmt.Fprintf(os.Stderr, "4. Your prompt: '%s'\n", prompt)
	} else {
		fmt.Fprintln(os.Stderr, "2. Repository content copied to clipboard")
		fmt.Fprintln(os.Stderr, "3. Paste content with Ctrl+V (Cmd+V on Mac)")
	}
}

func openURL(url, browser string) error {
	if browser == "" {
		browser = "default"
	}
	switch runtime.GOOS {
	case "darwin":
		if browser == "default" {
			return exec.Command("open", url).Start()
		}
		apps := map[string]string{
			"chrome":  "Google Chrome",
			"firefox": "Firefox",
			"safari":  "Safari",
			"edge":    "Microsoft Edge",
		}
		if app := apps[browser]; app != "" {
			return exec.Command("open", "-a", app, url).Start()
		}
		return exec.Command("open", "-a", browser, url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		if browser == "default" {
			return exec.Command("xdg-open", url).Start()
		}
		bins := map[string]string{
			"chrome":  "google-chrome",
			"firefox": "firefox",
			"edge":    "microsoft-edge",
		}
		if bin := bins[browser]; bin != "" {
			return exec.Command(bin, url).Start()
		}
		return exec.Command(browser, url).Start()
	}
}
