package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)
func IndexHandler(w http.ResponseWriter, r *http.Request){
	http.ServeFile(w, r, "index.html")

}
func UploadHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		log.Println("Ошибка: неверный метод")
		http.Error(w, "метод неверен", 405)
		return
	}
	err := r.ParseMultipartForm(10 << 20)
	if err != nil{
		log.Println("Ошибка ParseMultipartForm:", err)
		http.Error(w, "ParseMultipartForm error", http.StatusInternalServerError)
		return
	}
	file, header, err := r.FormFile("myFile")
	if err != nil{
		log.Println("Ошибка FormFile:", err)
		http.Error(w,"ошибка получения файла" , http.StatusInternalServerError)
	}
	defer file.Close()
	log.Println("Файл успешно получен:", header.Filename)

	tmp, err := io.ReadAll(file)
	if err != nil{
		http.Error(w, "io.ReadAll error", http.StatusInternalServerError)
	}

	out, err := service.ConvertAuto(string(tmp))
	if err != nil{
		http.Error(w, "service error", 405)
	}
	name := time.Now().Format("2000-12-04_09-08-09")
	ex := filepath.Ext(header.Filename)
	fileName := name + ex
	err = os.WriteFile(fileName, []byte(out), 0644)
	if err != nil{
		http.Error(w, "file create error", http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(out))
	
}