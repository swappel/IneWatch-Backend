package init

import "github.com/gin-gonic/gin"

func ProcessRegisKey(ctx *gin.Context) {
	regiskey := ctx.Query("regisKey")

	if regiskey == "pewpew" {
	}
}
