package bff

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Run() {
	// 初始化Gin引擎，自定义端口8080
	r := gin.Default()

	// 示例：聚合商品+用户信息接口
	r.GET("/bff/api/v1/goods/:id", func(c *gin.Context) {
		goodsID := c.Param("id")
		// 1. 调用商品微服务获取商品信息
		goodsInfo := map[string]interface{}{
			"goods_id":   goodsID,
			"goods_name": "iPhone 15",
			"price":      "5999.00",
			"stock":      1000,
		}
		// 2. 调用用户微服务获取用户权限（示例）
		userPerm := map[string]bool{
			"can_buy":     true,
			"can_comment": true,
		}
		// 3. 聚合返回给前端
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "success",
			"data": gin.H{
				"goods_info": goodsInfo,
				"user_perm":  userPerm,
			},
		})
	})

	// 启动BFF服务，端口自定义为8080
	addr := ":8080"
	if err := r.Run(addr); err != nil {
		panic("BFF服务启动失败: " + err.Error())
	}
	//localhost:8080/bff/api/v1/goods/:1
}
