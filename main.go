// Copyright (C) 2025-2026 Mia McMahill
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"odamaster/internal/serverlist"
	"odamaster/internal/update"
)

const MASTER_PORT = 15000

const MAX_SERVER_AGE = time.Minute * 5
const MAX_UNVERIFIED_SERVER_AGE = time.Minute

const SERVER_CHALLENGE = 5560020
const LAUNCHER_CHALLENGE = 777123

const MAX_UDP_PACKET_SIZE = 1400

var serverList *serverlist.ServerList

func addServer(addr *net.UDPAddr) {
	server := serverList.GetServer(addr)

	// server already exists?
	if server != nil {
		server.Age = time.Now()
		server.Pinged = false
		slog.Debug("Refreshed server", "address", addr)
		return
	}

	server = &serverlist.Server{
		Addr: *addr,
		Age:  time.Now(),
	}

	err := serverList.AddServer(server)
	if err != nil {
		slog.Warn("Failed to add server", "address", addr, "error", err)
	} else {
		slog.Info("New server registered", "address", addr, "total", serverList.Size())
	}
}

func readString(reader *bytes.Reader) string {
	buf := make([]byte, 0)
	for {
		char, err := reader.ReadByte()
		if err != nil || char == 0 {
			break
		}
		buf = append(buf, char)
	}
	return string(buf)
}

func addServerInfo(addr *net.UDPAddr, reader *bytes.Reader) {
	server := serverList.GetServer(addr)
	if server == nil {
		slog.Warn("Received server info from unknown server", "address", addr)
		return
	}

	if server.KeySent == 0 {
		slog.Warn("Received server info from server without key", "address", addr)
		return
	}

	var discard uint32
	binary.Read(reader, binary.LittleEndian, &discard)
	var keySent uint32
	binary.Read(reader, binary.LittleEndian, &keySent)

	if server.KeySent != keySent {
		slog.Warn("Received server info with mismatched key", "address", addr)
		return
	}

	server.Verified = true
	server.Age = time.Now()

	server.Hostname = readString(reader)
	binary.Read(reader, binary.LittleEndian, &server.Numplayers)
	binary.Read(reader, binary.LittleEndian, &server.Maxplayers)
	server.Curmap = readString(reader)
	var numpwads byte
	binary.Read(reader, binary.LittleEndian, &numpwads)

	server.Pwads = make([]string, numpwads)
	for i := range server.Pwads {
		server.Pwads[i] = readString(reader)
	}

	binary.Read(reader, binary.LittleEndian, &server.Gametype)
	binary.Read(reader, binary.LittleEndian, &server.Skill)
	binary.Read(reader, binary.LittleEndian, &server.Teamplay)
	binary.Read(reader, binary.LittleEndian, &server.Ctfmode)

	server.Players = make([]serverlist.Player, server.Numplayers)
	for i := range server.Players {
		server.Players[i] = serverlist.Player{}
		server.Players[i].Name = readString(reader)
		binary.Read(reader, binary.LittleEndian, &server.Players[i].Frags)
		binary.Read(reader, binary.LittleEndian, &server.Players[i].Ping)
		binary.Read(reader, binary.LittleEndian, &server.Players[i].Team)
	}
}

func sendServerInfo(addr *net.UDPAddr, conn *net.UDPConn) {
	buf := new(bytes.Buffer)

	binary.Write(buf, binary.LittleEndian, uint32(LAUNCHER_CHALLENGE))
	var verified_count int16
	for server := range serverList.Servers() {
		// skip ipv6 servers for old launchers
		if server.Verified && server.Addr.IP.To4() != nil {
			verified_count++
		}
	}
	binary.Write(buf, binary.LittleEndian, verified_count)

	for server := range serverList.Servers() {
		if !server.Verified {
			continue
		}

		ip := server.Addr.IP.To4()
		port := uint16(server.Addr.Port)
		for _, octet := range ip {
			binary.Write(buf, binary.LittleEndian, octet)
		}
		binary.Write(buf, binary.LittleEndian, port)
	}

	conn.WriteToUDP(buf.Bytes(), addr)
}

func handlePacket(n int, addr *net.UDPAddr, conn *net.UDPConn, reader *bytes.Reader) {
	var challenge uint32
	err := binary.Read(reader, binary.LittleEndian, &challenge)
	if err != nil {
		slog.Error("Failed to read challenge", "error", err)
		return
	}
	slog.Debug("Received packet", "address", addr, "challenge", challenge, "packetlen", n)
	switch challenge {
	case 0: // the c++ and python code have this, not sure why
	case SERVER_CHALLENGE:
		// actually handle server challenge
		if reader.Len() == 2 {
			// full response with server info
			var port uint16
			err := binary.Read(reader, binary.LittleEndian, &port)
			if err != nil {
				slog.Warn("Failed to read server port", "error", err)
				return
			}
			slog.Info("Received server heartbeat", "address", addr, "port", port)
			addr.Port = int(port)
			addServer(addr)
		} else if reader.Len() > 2 {
			// new server pinging master
			slog.Info("Received server info", "address", addr)
			addServerInfo(addr, reader)
		} else {
			// invalid packet, give error or warning
			slog.Warn("Received invalid server challenge")
		}
	case LAUNCHER_CHALLENGE:
		// actually handle launcher challenge
		slog.Info("Launcher requested list", "address", addr)
		sendServerInfo(addr, conn)
	default:
		slog.Warn("Received unknown challenge", "challenge", challenge)
	}
}

func pingServers(conn *net.UDPConn) {
	for server := range serverList.Servers() {
		if server.Pinged && !server.Verified {
			continue
		}
		server.KeySent = rand.Uint32N(0x7fffffff)

		buf := new(bytes.Buffer)
		binary.Write(buf, binary.LittleEndian, uint32(LAUNCHER_CHALLENGE))
		binary.Write(buf, binary.LittleEndian, server.KeySent)

		conn.WriteToUDP(buf.Bytes(), &server.Addr)

		server.Pinged = true
	}
}

func cullServers() {
	to_cull := make([]*serverlist.Server, 0)
	for server := range serverList.Servers() {
		if server.Verified {
			if time.Since(server.Age) > MAX_SERVER_AGE {
				to_cull = append(to_cull, server)
				slog.Info("Server timed out", "address", server.Addr)
			}
		} else {
			if time.Since(server.Age) > MAX_UNVERIFIED_SERVER_AGE {
				to_cull = append(to_cull, server)
				slog.Info("Unverified server timed out", "address", server.Addr)
			}
		}
	}
	for _, server := range to_cull {
		serverList.RemoveServer(server)
	}
}

func dumpServerListToFile(dir string) {
	if dir == "" {
		return
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		slog.Error("Failed to get absolute path", "error", err)
		return
	}

	if err := os.MkdirAll(abs, 0755); err != nil {
		slog.Error("Failed to create directory", "error", err)
		return
	}

	err = serverList.ToCSV(filepath.Join(abs, "serverlist.csv"))
	if err != nil {
		slog.Error("Failed to write serverlist.csv", "error", err)
		return
	}
}

func fetchUpdate(args []string) (bool, error) { return update.FetchUpdate() }
func installUpdate(args []string) error {
	if len(args) < 1 {
		return errors.New("too few args")
	}
	return update.InstallUpdate(args[0])
}

func run(args []string) error {
	runCmd := flag.NewFlagSet("run", flag.ExitOnError)
	serverFile := runCmd.String("filedir", "", "Directory to write serverlist.csv to")
	port := runCmd.Int("port", MASTER_PORT, "Port to listen on")
	runCmd.Parse(args)

	// TODO: also allow setting the port from odamaster.json
	if *port < 1 || *port > 65535 {
		return fmt.Errorf("%d is an invalid port number (must be 1-65535)", *port)
	}

	conn, err := net.ListenUDP("udp", &net.UDPAddr{Port: *port})
	if err != nil {
		slog.Error(fmt.Sprintf("Failed to listen on port %d", *port), "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	slog.Info("Odamex Master Started.")

	buf := make([]byte, MAX_UDP_PACKET_SIZE)
	serverList = serverlist.New()

	next_ping := time.Now().Add(time.Second * 5)

	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			slog.Error("Failed to read from UDP", "error", err)
			continue
		}
		handlePacket(n, addr, conn, bytes.NewReader(buf[:n]))
		cullServers()
		if time.Now().After(next_ping) {
			dumpServerListToFile(*serverFile)
			pingServers(conn)
			next_ping = time.Now().Add(time.Second * 5)
		}
	}
}

func version() error {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return fmt.Errorf("could not get build info")
	}

	var (
		commit     string
		commitTime string
		dirty      bool
	)

	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			commit = setting.Value
		case "vcs.time":
			commitTime = setting.Value
		case "vcs.modified":
			dirty = setting.Value == "true"
		}
	}

	if commit == "" {
		commit = "devel-unknown"
	}

	if dirty {
		commit += "-dirty"
	}

	if commitTime == "" {
		commitTime = "unknown"
	}

	fmt.Printf("odamaster %s (%s), %s/%s, %s\n", commit, commitTime, runtime.GOOS, runtime.GOARCH, info.GoVersion)

	return nil
}

func configureLogs(format, level string) error {
	var logLevel slog.Level

	if err := logLevel.UnmarshalText([]byte(level)); err != nil {
		return fmt.Errorf("invalid log level %q", level)
	}

	options := &slog.HandlerOptions{
		Level: logLevel,
	}

	var handler slog.Handler

	// TODO: systemd has an official go module for journal log format
	//       could maybe add that as an option here
	switch format {
	case "text":
		slog.SetLogLoggerLevel(logLevel)
		handler = slog.Default().Handler()
	case "structured":
		handler = slog.NewTextHandler(os.Stderr, options)
	case "json":
		handler = slog.NewJSONHandler(os.Stderr, options)
	default:
		return fmt.Errorf("invalid log format %q", format)
	}

	slog.SetDefault(slog.New(handler))
	return nil
}

func main() {
	logFormat := flag.String("log-format", "text", "Log format (text,structured,json)")
	logLevel := flag.String("log-level", "info", "Log level (debug,info,warn,error)")
	flag.Parse()

	if err := configureLogs(*logFormat, *logLevel); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	args := flag.Args()

	if len(args) < 1 {
		printUsage()
		os.Exit(1)
	}

	var err error

	switch args[0] {
	case "run":
		err = run(args[1:])
	case "update":
		updateFound, err := fetchUpdate(args[1:])
		if !updateFound && err == nil {
			fmt.Println("No update available")
			os.Exit(2)
		}
	case "install-update":
		err = installUpdate(args[1:])
	case "version":
		err = version()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown subcommand: %s\n", args[0])
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`Usage: %s [global options] <command> [options]

Commands:
  run      Run the master server
  update   Check for and install updates
  version  Print version

Global Options:
`, filepath.Base(os.Args[0]))
	flag.PrintDefaults()
}
