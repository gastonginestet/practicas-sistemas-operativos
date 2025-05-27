package main

import (
	"app/handlers"
	"log"
	"net/http"
)

func main() {
	// Crea un manejador de archivos que sirve archivos desde rootDir
	//fs := http.FileServer(http.Dir("/"))

	// Asocia el manejador a la ruta raíz
	http.HandleFunc("/", handlers.HomeHandler)
	//http.Handle("/fs", handlers.AddPrefixToRedirect(http.StripPrefix("/fs/", fs), "/fs/"))
	http.HandleFunc("/resources/", handlers.HandlerResources("/resources/"))
	http.HandleFunc("/mem/", handlers.MemHandler)
	http.HandleFunc("/mem/alloc/", handlers.AllocHandler)

	// Inicia el servidor en el puerto 8080
	log.Println("Servidor iniciado en http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
