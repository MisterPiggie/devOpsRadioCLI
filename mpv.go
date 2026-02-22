package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"syscall"
	"time"
)

type mpvCmd struct {
	Command []any	`json:"command"`
}

type Player struct {
	cmd 	*exec.Cmd
	conn 	net.Conn
	scanner *bufio.Scanner
}

func makeAPlayer(url string) (*Player, error) {

	var player Player

	cmd := exec.Command("mpv", "--input-ipc-server=/tmp/mpv.sock",
	"--no-video", url)

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Pdeathsig: syscall.SIGKILL,
	}
	err := cmd.Start()
	if err != nil {
		return nil, err
	}  
	player.cmd = cmd

	timeStarting := time.Now()
	for {
		player.conn, err = net.Dial("unix", "/tmp/mpv.sock")
		if err == nil {
			break
		}
		if time.Now().After(timeStarting.Add(time.Second*10)) {
			return nil, fmt.Errorf("Too long connecting to socket")

		}
		time.Sleep(50*time.Millisecond)
	}
	player.scanner = bufio.NewScanner(player.conn)
	return &player, nil
}

func (p *Player) sendCmd(args ...any) (map[string]any, error) {
	var resp map[string]any
	data, err := json.Marshal(mpvCmd{Command: args})
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	_, err = p.conn.Write(data)
	if err != nil {
		return nil, err
	}

	p.scanner.Scan()
	err = json.Unmarshal(p.scanner.Bytes(), &resp)
	if err != nil {
		return nil, err
	}

	return resp, nil
}


	

