package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

var (
	mu          sync.Mutex
	allocations [][]byte
	totalAlloc  int64 = 0
)

func MemHandler(w http.ResponseWriter, r *http.Request) {
	totalMem, usedMem := getMemoryUsage()

	mu.Lock()
	currentAlloc := totalAlloc
	mu.Unlock()

	body := template.HTML(fmt.Sprintf(`
<p><strong>Memoria Total:</strong> %d MiB</p>
<p><strong>Memoria Utilizada:</strong> %d MiB</p>
<p><strong>Memoria Reservada por el Programa:</strong> %d MiB</p>
<p><a href="/mem/alloc">Aumentar Reserva de Memoria</a></p>
`, totalMem, usedMem, currentAlloc/(1024*1024)))

	html, error := RenderTemplate("Memoria", body)
	if error != nil {
		http.Error(w, "Error al renderizar la plantilla", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, html)

}

func AllocHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	var nextAlloc int64 = 1 * 1024 * 1024 // 1 MiB
	if totalAlloc > 0 {
		nextAlloc = totalAlloc
	}

	b := make([]byte, nextAlloc)
	for i := range b {
		b[i] = 0
	}
	allocations = append(allocations, b)
	totalAlloc += nextAlloc

	http.Redirect(w, r, "/mem", http.StatusSeeOther)
}

func getMemoryUsage() (totalMiB, usedMiB int64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		log.Printf("Error al leer /proc/meminfo: %v", err)
		return
	}

	var memTotal, memAvailable int64
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			memTotal, _ = strconv.ParseInt(fields[1], 10, 64)
		}
		if strings.HasPrefix(line, "MemAvailable:") {
			fields := strings.Fields(line)
			memAvailable, _ = strconv.ParseInt(fields[1], 10, 64)
		}
	}

	totalMiB = memTotal / 1024
	usedMiB = (memTotal - memAvailable) / 1024
	return
}
