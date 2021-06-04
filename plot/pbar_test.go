package plot_test

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
	"git.sr.ht/~rj/sgr/plot"
)

func ExampleProgressBar_no_ansi() {
	// A SGR formatter that disables ANSI escape sequences.
	f := (*sgr.Formatter)(nil)

	for i := 0; i <= 5; i++ {
		v := float64(i) * 0.2
		fmt.Printf("[%20f] %3.0f%%\n",
			plot.ProgressBar(f, v, sgr.Green, sgr.Default),
			v*100)
	}

	// Output:
	// [                    ]   0%
	// [===>                ]  20%
	// [=======>            ]  40%
	// [===========>        ]  60%
	// [===============>    ]  80%
	// [===================>] 100%
}
