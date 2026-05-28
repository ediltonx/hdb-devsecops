package main
import (
"net/http"
"net/http/httptest"
"os"
"testing"
"time" // Adicionado para usar funções do pacote time
)
func TestMainHandler(t *testing.T) {
greeting := "Test Message"
req := httptest.NewRequest("GET", "/", nil)
w := httptest.NewRecorder()
handler(greeting).ServeHTTP(w, req)
if w.Code != http.StatusOK {
t.Errorf("Expected status OK but got %v", w.Code)
}
if w.Body.String() != greeting+"\n" {
t.Errorf("Expected body %s but got %s", greeting+"\n", w.Body.String())
}
}
func TestHandlerWithEnvVars(t *testing.T) {
// Teste com variável de ambiente MESSAGE definida
os.Setenv("MESSAGE", "Olá, Mundo!")
defer os.Unsetenv("MESSAGE") // Limpa a variável de ambiente após o teste
req := httptest.NewRequest("GET", "/", nil)
w := httptest.NewRecorder()
handler(os.Getenv("MESSAGE")).ServeHTTP(w, req)
if w.Code != http.StatusOK {
t.Errorf("Expected status OK but got %v", w.Code)
}
if w.Body.String() != "Olá, Mundo!\n" {
t.Errorf("Expected body 'Olá, Mundo!' but got %s", w.Body.String())
}
}

func TestHandlerWithDefaultMessage(t *testing.T) {

// Teste sem variável de ambiente MESSAGE definida
os.Unsetenv("MESSAGE")
req := httptest.NewRequest("GET", "/", nil)
w := httptest.NewRecorder()
handler("Mensagem Padrão!!").ServeHTTP(w, req)
if w.Code != http.StatusOK {
t.Errorf("Expected status OK but got %v", w.Code)
}
if w.Body.String() != "Mensagem Padrão!!\n" {
t.Errorf("Expected body 'Mensagem Padrão!!' but got %s", w.Body.String())
}
}
func TestServerInitialization(t *testing.T) {
os.Setenv("PORT", "9090")
defer os.Unsetenv("PORT") // Limpa a variável de ambiente após o teste
// Inicia o servidor em uma goroutine
go func() {
main()
}()
// Dá um tempo para o servidor inicializar
tchan := make(chan bool)
go func() {
http.Get("http://localhost:9090/")
tchan <- true
}()
select {
case <-tchan:
// Servidor iniciou corretamente
case <-time.After(3 * time.Second): // Corrigido para usar time.After e timeout de 3 segundos
t.Fatal("Expected server to start but timed out")
}
}

