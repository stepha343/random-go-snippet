// Random small Go snippet
// Author：FDE WorkMate
package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// randInt 返回 [min, max] 区间内的随机整数
func randInt(r *rand.Rand, min, max int) int {
	return min + r.Intn(max-min+1)
}

// randWord 用给定字母表拼一个随机字符串
func randWord(r *rand.Rand, alphabet string, n int) string {
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteByte(alphabet[r.Intn(len(alphabet))])
	}
	return sb.String()
}

// shuffle 就地洗牌（Fisher-Yates）
func shuffle(r *rand.Rand, s []int) {
	for i := len(s) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		s[i], s[j] = s[j], s[i]
	}
}

func main() {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	dice := randInt(r, 1, 6)
	id := randWord(r, "abcdefghijklmnopqrstuvwxyz0123456789", 8)
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	shuffle(r, nums)

	fmt.Println("[random-go-snippet] dice:", dice)
	fmt.Println("[random-go-snippet] id:  ", id)
	fmt.Println("[random-go-snippet] deck:", nums)
}
