package api

import (
	"log"
	"net/http"

	"github.com/netu-VV/final-diploma-work/pkg/nextdate"
)

// NextDateHandler обработчик для /api/nextdate
func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	nowParam := r.FormValue("now")

	if date == "" || repeat == "" {
		http.Error(w, "Параметры date и repeat обязательны", http.StatusBadRequest)
		return
	}

	now, err := parseNowParameter(nowParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := nextdate.NextDate(now, date, repeat)
	if err != nil {
		log.Printf("Ошибка NextDate: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
	log.Printf("NextDate: now=%s, date=%s, repeat=%s -> result=%s",
		now.Format(DateFormat), date, repeat, result)
}
