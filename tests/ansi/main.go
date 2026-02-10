package main

import "github.com/mr-lasoma/lncho"

func main() {
	logger := lncho.GetInstance()

	logger.DebugANSI("Testlncho.")
}
