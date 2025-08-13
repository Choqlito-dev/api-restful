package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// album de datos
type album struct {
	ID string `json:"id"`
	Titulo string `json:"titulo"`
	Artista string `json:"artista"`
	Precio float64 `json:"precio"`
}

// lista de datos
var albums = []album{
	{ ID: "1", Titulo: "Metro de medellin", Artista: "Pablito clavo un calvito", Precio: 500.00 },
	{ ID: "2", Titulo: "La mona liza", Artista: "Fabiola Martines", Precio: 54.76 },
	{ ID: "3", Titulo: "Estatua de la libertad", Artista: "Juan Gordelio", Precio: 100.10 },
}

// iniciar el servidor con la ruta del album
func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.GET("/albums/:id", getAlbumByID)
	router.POST("/albums", postAlbums)

	router.Run("localhost:8080")

}

// responder datos de todos los albumnes de los json
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// agrega un álbum desde JSON recibido en el cuerpo de la solicitud.
func postAlbums(c *gin.Context) {
	var newAlbum album

	// llamar a BindJSON para vincular el json recibido a
	// newAlbum
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	// agregar el nuevo album a el slice
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// localiza el álbum con valor de ID que coincide con el parámetro id enviado por el cliente y luego devuelve ese álbum como respuesta.
func getAlbumByID(c *gin.Context) {
	id := c.Param("id")

	// recorre la lista de álbumes en busca de un álbum con valor de ID que coincida con el parámetro.
	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	// si no encuentra el album manda un 404 not found 
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album no encontrado"})

}
