package main

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
)

type Req struct {
	Prompt string `form:"prompt"`
}

func main() {
	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	router.GET("/generate-image", func(c *gin.Context) {
		req := Req{}
		err := c.ShouldBind(&req)
		if err != nil {
			c.JSON(400, gin.H{
				"message": err.Error(),
			})
			return
		}
		if req.Prompt == "" {
			c.JSON(400, gin.H{
				"message": "prompt is required",
			})
			return
		}
		imageURL := generateImageRequest(req.Prompt)
		c.JSON(200, gin.H{
			"image_url": imageURL,
		})
	})

	err := router.Run(":8899")
	if err != nil {
		panic(err.Error())
	}
}

func generateImageRequest(prompt string) string {
	client := arkruntime.NewClientWithApiKey("25018945-173f-49d9-a786-70a4c447eab5")
	ctx := context.Background()

	generateReq := model.GenerateImagesRequest{
		Model:          "doubao-seedream-4-0-250828",
		Prompt:         prompt,
		Size:           volcengine.String("2K"),
		ResponseFormat: volcengine.String(model.GenerateImagesResponseFormatURL),
		Watermark:      volcengine.Bool(true),
	}

	imagesResponse, err := client.GenerateImages(ctx, generateReq)
	if err != nil {
		fmt.Printf("generate images error: %v\n", err)
		return ""
	}

	fmt.Printf("%s\n", *imagesResponse.Data[0].Url)
	return *imagesResponse.Data[0].Url
}
