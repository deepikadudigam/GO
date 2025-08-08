import (
    "net/http"
)

type HelloHandler struct{}
func (h *HelloHandler) ServerHTTP(w http.RespondeWriter, r*http.request) {
	w.write([byte("hello world")])
}

func main() {
	http.ListenAndServe("127.0.0.1:8080", &HelloHandler{})
}