package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func render2Columns2Rows(htmlData1 string, htmlData2 string, htmlData3 string, htmlData4 string) string {
	template := `
<div class="fixed-grid">
<div class="grid">
<div class="cell" style="overflow-y: auto; max-height: 400px;">
%s
</div>
<div class="cell" style="overflow-y: auto; max-height: 400px;">
%s
</div>
<div class="cell" style="overflow-y: auto; max-height: 400px;">
%s
</div>
<div class="cell" style="overflow-y: auto; max-height: 400px;">
%s
</div></div>`
	htmlData := fmt.Sprintf(template, htmlData1, htmlData2, htmlData3, htmlData4)
	return htmlData
}

func browsePath(w http.ResponseWriter, r *http.Request, prefix string) (string, error) {
	var htmlData string
	// Remove the prefix from the path
	// Remove the prefix from the request URL
	unscaped_path, err := url.PathUnescape(r.URL.Path)
	if err != nil {
		return "", err
	}
	browse_path, _ := strings.CutPrefix(unscaped_path, prefix)
	browse_path = "/" + browse_path

	log.Printf("Browsing path: %s, ulr path: %s", browse_path, unscaped_path)
	fi, err := os.Stat(browse_path)
	if err != nil {
		return "", err
	}

	if fi.IsDir() {
		f, err := os.Open(browse_path)
		if err != nil {
			http.Error(w, "Error opening directory", http.StatusInternalServerError)
			return "", err
		}

		files, err := f.Readdir(-1)
		if err != nil {
			http.Error(w, "Error reading directory", http.StatusInternalServerError)
			return "", err
		}

		htmlData = "<h1>Directory: " + browse_path + "</h1><ul>"
		htmlData += "<li><a href=\"" + prefix + browse_path + "/..\">..</a></li>"
		for _, file := range files {
			name := file.Name()
			link := prefix + browse_path + "/" + name
			htmlData += "<li><a href=\"" + link + "\">" + name + "</a></li>"
		}
		htmlData += "</ul>"
	} else {
		http.ServeFile(w, r, browse_path)
	}

	return htmlData, nil
}

// processes is a function that returns a list of processes, for each process
// returns PID, User and Name
// implement it using the ps command and parsing the output to generate a html string
func getProcesses() (string, error) {
	// implement it
	cmd := "ps -eo pid,user,comm"
	cmdOutput, err := exec.Command("sh", "-c", cmd).Output()
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(cmdOutput), "\n")
	var htmlData string
	htmlData += "<h1>Processes</h1><table><tr><th>PID</th><th>User</th><th>Name</th></tr>"
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		user := fields[1]
		name := strings.Join(fields[2:], " ")
		htmlData += fmt.Sprintf("<tr><td>%d</td><td>%s</td><td>%s</td></tr>", pid, user, name)
	}
	htmlData += "</table>"
	return htmlData, nil
}

// get network interfaces and their IP addresses
// implement it using the ip command and parsing the output to generate a html string
func getNetworkInterfaces() (string, error) {
	cmd := "ip -o -f inet addr show | awk '{print $2, $4}'"
	cmdOutput, err := exec.Command("sh", "-c", cmd).Output()
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(cmdOutput), "\n")
	var htmlData string
	htmlData += "<h1>Network Interfaces</h1><table><tr><th>Interface</th><th>IP Address</th></tr>"
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		interfaceName := fields[0]
		ipAddress := fields[1]
		htmlData += fmt.Sprintf("<tr><td>%s</td><td>%s</td></tr>", interfaceName, ipAddress)
	}
	htmlData += "</table>"
	return htmlData, nil
}

// get environment variables and their values
// implement it in native go
func getEnvironmentVariables() (string, error) {
	envVars := os.Environ()
	var htmlData string
	htmlData += "<h1>Environment Variables</h1><table><tr><th>Variable</th><th>Value</th></tr>"
	for _, envVar := range envVars {
		parts := strings.SplitN(envVar, "=", 2)
		if len(parts) != 2 {
			continue
		}
		variable := parts[0]
		value := parts[1]
		htmlData += fmt.Sprintf("<tr><td>%s</td><td>%s</td></tr>", variable, value)
	}
	htmlData += "</table>"
	return htmlData, nil
}

func HandlerResources(prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		browserHtml, err := browsePath(w, r, prefix)
		if err != nil {
			return
		}
		processesHtml, err := getProcesses()
		if err != nil {
			http.Error(w, "Error al obtener los procesos", http.StatusInternalServerError)
			return
		}

		networkHtml, err := getNetworkInterfaces()
		if err != nil {
			http.Error(w, "Error al obtener las interfaces de red", http.StatusInternalServerError)
			return
		}

		// get environment variables and their values
		envHtml, err := getEnvironmentVariables()
		if err != nil {
			http.Error(w, "Error al obtener las variables de entorno", http.StatusInternalServerError)
			return
		}

		// Create a two column layout using flexbox and bulma css to show browserHtml and processesHtml
		htmlData := render2Columns2Rows(browserHtml, processesHtml, networkHtml, envHtml)

		body := template.HTML(htmlData)
		html, error := RenderTemplate("Recursos", body)
		if error != nil {
			http.Error(w, "Error al renderizar la plantilla", http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, html)
	}
}
