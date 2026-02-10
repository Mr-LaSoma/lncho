package main

import "github.com/mr-lasoma/lncho"

func main() {
	logger := lncho.GetInstance()

	logger.DebuglnANSI("I'm a debug message")

	logger.InfolnANSI("I'm an info message")
	logger.WarnfANSI("I'm a %s message!\n", "warn")

	logger.ErrorANSI("I'm an error message!!\n")
	logger.FatallnANSI("I'm a fatal message!!!!")
}
