package main

import (
	"crypto/rand"                            //用于生成加密安全的随机数,比math/rand安全
	"encoding/binary"                        //用于处理字节转换
	"github.com/bishopfox/sliver/client/cli" //Sliver C2 客户端CLI组件
	insecureRand "math/rand"                 //GO标准库中的非加密随机数 起别名insecureRand
	"time"                                   //用于获取当前时间
)

// Go语言的特殊函数,用于初始逻辑,在main()之前执行
func init() {
	buf := make([]byte, 8)   //创建一个长度为8的字节切片
	_, err := rand.Read(buf) //用于存储加密安全的随机数
	if err != nil {
		insecureRand.Seed(int64(time.Now().Unix()))
	} else {
		insecureRand.Seed(int64(binary.LittleEndian.Uint64(buf)))
	}
}

func main() {
	cli.Execute()
}
