package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"time"
)

type Device struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	IP          string `json:"ip"`
	RoutingType string `json:"routing_type"`
}

const logFileName = "network_v16.log"

func main() {
	http.HandleFunc("/", handleRequest)

	fmt.Println("Сервер запущено на http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getLog(w, r)
	case http.MethodPost:
		addLog(w, r)
	case http.MethodDelete:
		clearLog(w, r)
	default:
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
	}
}

// GET
func getLog(w http.ResponseWriter, r *http.Request) {
	data, err := ioutil.ReadFile(logFileName)
	if err != nil {
		fmt.Fprint(w, "Лог-файл порожній або не створений.")
		return
	}
	w.Write(data)
}

// POST
func addLog(w http.ResponseWriter, r *http.Request) {
	var dev Device
	err := json.NewDecoder(r.Body).Decode(&dev)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logEntry := fmt.Sprintf("[%s] Name: %s | Type: %s | IP: %s | Routing: %s\n",
		timestamp, dev.Name, dev.Type, dev.IP, dev.RoutingType)

	f, err := os.OpenFile(logFileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	f.WriteString(logEntry)
	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, "Запис успішно додано до логу.")
}

// DELETE
func clearLog(w http.ResponseWriter, r *http.Request) {
	err := os.Remove(logFileName)
	if err != nil {
		fmt.Fprint(w, "Лог-файл вже порожній.")
		return
	}
	fmt.Fprint(w, "Лог-файл успішно очищено.")
}
