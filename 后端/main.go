package main

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"sync"
	"time"
)

// 生成随机数
func rand_product(s []int) {
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < len(s); i++ {
		s[i] = rand.Intn(9)
	}
}

// 60秒内，同⼀⼿机号不能重复获取验证码
var (
	lastphonetime = make(map[string]time.Time) //时间
	mutex         sync.Mutex                   //锁
	password      = make(map[string]int)       //存储验证码

)

// // 记录时间
// func reportTime(phone string) {
// 	mutex.Lock()
// 	defer mutex.Unlock()
// 	//当前时间
// 	lastphonetime[phone] = time.Now()
// }

// // 检查时间
// func checktime(phone string) bool {
// 	mutex.Lock()
// 	defer mutex.Unlock()
// 	lasttime, exit := lastphonetime[phone]
// 	if !exit {
// 		return true
// 	}
// 	return time.Since(lasttime) > 60*time.Second
// }

// func ifsendfCode(phone string) error {
// 	if !checktime(phone) {
// 		return fmt.Errorf(" 60秒内,同⼀⼿机号不能重复获取验证码")
// 	}
// 	reportTime(phone)
// 	//同一手机号不超过5次 （问题：如何当日限制5次，目前只实现了限制5次）
// 	cont++
// 	if cont > 5 {
// 		return fmt.Errorf("当日最多发送5次验证码")
// 	}
// 	return nil
// }
//如下函数即将上面三个函数合一

// 是否发送验证码
var cont int

func cansendCode(phone string) error {
	mutex.Lock()
	defer mutex.Unlock() //加锁
	//60秒内,同⼀⼿机号不能重复获取验证码
	lastTime, exits := lastphonetime[phone]
	if exits && time.Since(lastTime) <= 60*time.Second { //检验存在和是否再60秒之内
		return fmt.Errorf("60秒内,同⼀⼿机号不能重复获取验证码")
	}
	if cont > 4 {
		return fmt.Errorf("当日最多发送5次验证码")
	}
	//记录时间
	lastphonetime[phone] = time.Now()
	cont++ //发送次数
	return nil
}

// 验证验证码是否有效
func judgecode(phone string, m int) bool {
	mutex.Lock()
	defer mutex.Unlock()
	info, exit := password[phone]
	if !exit {
		return false
	}
	return info == m && time.Since(lastphonetime[phone]) <= 5*time.Minute
}

// 登录后删除验证码
func clear(phone string) {
	mutex.Lock()
	defer mutex.Unlock()
	delete(password, phone)
}

func main() {
	fmt.Println("请输入手机号")
	var phone string
	fmt.Scanln(&phone)

	//判定手机号
	reg := regexp.MustCompile(`^1[3-9]\d{9}$`)
	result1 := reg.FindAllStringSubmatch(phone, 11)
	if len(result1) == 0 {
		fmt.Println("登录失败,请输入正确手机号码")

	} //判断手机号 https://studygolang.com/pkgdoc 语法链接

	if len(result1) != 0 {
		//判断是否生成验证码
		//循环选择
		for {
			var result2 int
			var order int
			fmt.Println("输⼊1:表⽰使⽤验证码登录	输⼊2:表⽰获取验证码")
			fmt.Scanln(&order)
			switch order {
			case 1:
				var m int
				fmt.Println("输入验证码")
				fmt.Scanln(&m) //输入验证码
				code, _ := password[phone]
				if m == code {
					if judgecode(phone, m) {
						fmt.Println("登录成功")
						clear(phone)
						return
					}
					if !judgecode(phone, m) {
						fmt.Println("超时")
					}
				} else {
					fmt.Println("请输入正确验证码")
				}
			case 2:

				if err := cansendCode(phone); err != nil { //验证是否可发送验证码，并输出错误结果
					fmt.Println("发送失败，", err)
				} else {
					//生成随机数
					n := 6
					s := make([]int, n)
					rand_product(s)

					//类型转化  []int>>str>>int
					var str string

					for _, date := range s {
						str += strconv.Itoa(date) // 遍历切片并拼接字符串strconv.Itoa(date)：将整数 date 转换为字符串str
					}
					result2, _ = strconv.Atoi(str) //strconv.Atoi(str)：将字符串str转换回整数result2 Atoi 是 "ASCII to Integer" 的缩写。因为一定为整数类型所以省去了err
					fmt.Printf("验证码：")
					fmt.Println(result2)
					password[phone] = result2
				}
			default:
				fmt.Println("无效操作")
			}
		}
	}

}
