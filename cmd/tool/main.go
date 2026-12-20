package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func main() {
	sc := bufio.NewScanner(os.Stdin)
	count := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && len(line) < 53 { count++ }
	}
	fmt.Printf("http_redirects=%d\n", count)
}