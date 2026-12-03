package actioninfo

import (
	"fmt"
	"log"
	//"github.com/Yandex-Practicum/tracker/internal/daysteps"
	//"github.com/Yandex-Practicum/tracker/internal/trainings"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println(err)
			continue
		}
		info, err1 := dp.ActionInfo()
		if err1 != nil {
			log.Println(err1)
			continue
		}
		fmt.Println(info)
	}
}
