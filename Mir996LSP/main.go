package main

import (
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/rifflock/lfshook"
	"github.com/yinfei8/jrpc2/channel"

	"robslove.com/mir996/lsp"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	log "github.com/sirupsen/logrus"
)

func cmdRPC() {
	setLog(log.DebugLevel)

	log.Debug("local stat running ....")
	Server := lsp.CreateServer()
	Server.Start(channel.Header("")(os.Stdin, os.Stdout))

	log.Debug("Server started ....")
	if err := Server.Wait(); err != nil {
		log.Debugf("Server exited: %v", err)
	}
	log.Debug("Server exited return")
}

func socketRPC() {
	setLog(log.DebugLevel)

	log.Debug("socket running ....")

	lst, err := net.Listen("tcp", "localhost:6969")
	if err != nil {
		log.Errorf("Listen: %v", err)
		return
	}

	var wg sync.WaitGroup
	for {
		conn, err := lst.Accept()
		log.Debug("accept new conn ....")
		Server := lsp.CreateServer()
		if err != nil {
			if channel.IsErrClosing(err) {
				err = nil
			} else {
				log.Errorf("Error accepting new connection: %v", err)
			}
			wg.Wait()
			log.Errorf("Error accepting new connection: %v", err)
			return
		}
		ch := channel.Header("")(conn, conn)
		wg.Add(1)
		go func() {
			defer wg.Done()
			Server.Start(ch)
			if err := Server.Wait(); err != nil && err != io.EOF {
				log.Debugf("Server exited: %v", err)
			}

			log.Debugf("Server exited end: %v", err)
		}()
	}
}

func GetAppPath() string {
	file, _ := exec.LookPath(os.Args[0])
	path, _ := filepath.Abs(file)
	index := strings.LastIndex(path, ".")

	return path[:index]
}

func setLog(level log.Level) {
	wd := GetAppPath()
	writer, err := rotatelogs.New(
		wd+"/log/%Y%m%d%H.txt",
		rotatelogs.WithRotationTime(time.Hour*24),
		rotatelogs.WithMaxAge(time.Hour*24*30),
	)
	if err != nil {
		panic(err)
	}

	writerMap := lfshook.WriterMap{
		log.DebugLevel: writer,
		log.InfoLevel:  writer,
		log.WarnLevel:  writer,
		log.ErrorLevel: writer,
		log.FatalLevel: writer,
		log.PanicLevel: writer,
	}

	formatter := new(log.TextFormatter)
	formatter.FullTimestamp = true
	log.AddHook(lfshook.NewHook(writerMap, formatter))

	log.SetLevel(level)
}

func main() {
	//defer xutils.PrintPanicStack()

	// 开发时使用socketRPC()，发布时使用cmdRPC()
	//socketRPC()
	cmdRPC()
}
