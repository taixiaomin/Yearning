package model

import (
	"context"
	"fmt"
	mmsql "github.com/go-sql-driver/mysql"
	"golang.org/x/net/proxy"
	drive "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"net"
	"testing"
	"time"
)

func TestConnectMysql_Socket5(t *testing.T) {
	dbUser := "taixiaomin"
	dbPassword := "PctX8LrqT8e37yeNw3LY"
	dbHost := "v4b-id-prod-b2c-replica-1.cdx3xilong6d.ap-southeast-1.rds.amazonaws.com"
	dbPort := "3306"
	dbName := "transport"

	// 1. 创建 SOCKS5 代理拨号器
	socksDialer := newSocket5()

	// 2. 注册 MySQL 驱动的拨号上下文
	mmsql.RegisterDialContext("tcp", func(ctx context.Context, addr string) (net.Conn, error) {
		if contextDialer, ok := socksDialer.(proxy.ContextDialer); ok {
			return contextDialer.DialContext(ctx, "tcp", addr)
		}
		return socksDialer.Dial("tcp", addr)
	})

	// 3. 构建 DSN（数据源名称）
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	// 4. 使用 GORM 连接数据库
	db, err := gorm.Open(drive.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}

	// 5. 获取底层 sql.DB 对象进行连接池配置
	sqlDB, err := db.DB()
	if err != nil {
		panic(fmt.Sprintf("Failed to get DB instance: %v", err))
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// 6. 测试数据库连接
	err = sqlDB.Ping()
	if err != nil {
		panic(fmt.Sprintf("Failed to ping database: %v", err))
	}

	var data []DeliveryOrder
	err = db.Model(&DeliveryOrder{}).Limit(1).Find(&data).Error
	if err != nil {
		panic(fmt.Sprintf("Failed to ping database: %v", err))
	}

	fmt.Println(data)
	fmt.Println("Successfully connected to MySQL via SOCKS5 proxy!")
}

type DeliveryOrder struct {
	Id               uint64 `json:"id" form:"id" gorm:"column:id"`
	DeliveryOrderNo  string `json:"deliveryOrderNo" form:"deliveryOrderNo" gorm:"column:delivery_order_no"`
	TransportOrderNo string `json:"transportOrderNo" form:"transportOrderNo" gorm:"column:transport_order_no"`
}

func (v DeliveryOrder) TableName() string {
	return "delivery_order"
}
