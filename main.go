
package main

import "github.com/google/licensecheck"
import "os"
import "fmt"

func main() {

	fmt.Println("LICENSE_MIT_working.txt:")

	buffer1, err1 := os.ReadFile("LICENSE_MIT_working.txt")
	
	if err1 == nil {

		coverage := licensecheck.Scan(buffer1)

		fmt.Printf("%.1f%% of text covered by licenses:\n", coverage.Percent)

		for _, m := range coverage.Match {
			fmt.Printf("%s at [%d:%d] IsURL=%v\n", m.ID, m.Start, m.End, m.IsURL)
		}

	} else {
		fmt.Println(err1.Error())
	}

	fmt.Println("LICENSE_MIT_broken.txt:")

	buffer2, err2 := os.ReadFile("LICENSE_MIT_broken.txt")
	
	if err2 == nil {

		coverage := licensecheck.Scan(buffer2)

		fmt.Printf("%.1f%% of text covered by licenses:\n", coverage.Percent)

		for _, m := range coverage.Match {
			fmt.Printf("%s at [%d:%d] IsURL=%v\n", m.ID, m.Start, m.End, m.IsURL)
		}

	} else {
		fmt.Println(err2.Error())
	}

}
