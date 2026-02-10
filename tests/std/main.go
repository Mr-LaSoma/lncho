package main

import (
	"time"

	"github.com/mr-lasoma/lncho"
)

func main() {
	logger := lncho.GetInstance()

	t := time.Now()

	logger.Debugln("Hey! I'm Federico, how are you?")
	logger.Warnln("Federico got poisoned!!")
	logger.Error("Oh no! I'm going to died if i don't find an antidote -> ")

	logger.Level(lncho.LEVEL_Error)
	logger.TimeStamp(false)

	logger.Info("Yeah I've found it!")
	logger.Fatalf(";-; ! {Federico died in %fs}\n", time.Since(t).Seconds())
}
