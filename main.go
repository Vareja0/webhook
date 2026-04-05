package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type Mensagem struct {
	ID       int    `json:"id"`
	Conteudo string `json:"mensagem"`
}

var (
	mensagensDB = []Mensagem{}
	mu          sync.Mutex
)

func main() {
	r := gin.Default()

	r.POST("/webhook", func(c *gin.Context) {
		var novaMsg Mensagem

		if err := c.ShouldBindJSON(&novaMsg); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "Formato inválido ou campos ausentes"})
			return
		}

		mu.Lock()
		mensagensDB = append(mensagensDB, novaMsg)
		mu.Unlock()

		c.JSON(http.StatusCreated, gin.H{"status": "Mensagem salva", "dado": novaMsg})
	})

	r.GET("/mensagens", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, mensagensDB)
	})

	r.Run(":8080")
}
