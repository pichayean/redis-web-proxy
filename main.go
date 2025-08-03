package main

import (
    "fmt"
    "io"
    "log"
    "net"
    "net/http"
)

func main() {
    // Run TCP proxy
    go startTCPProxy("0.0.0.0:8080", "redis:6379")

    // Run HTTP health API
    http.HandleFunc("/alive", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        fmt.Fprintln(w, "OK")
    })

    log.Println("HTTP API on :8081")
    log.Fatal(http.ListenAndServe(":8081", nil))
}

func startTCPProxy(listenAddr, targetAddr string) {
    listener, err := net.Listen("tcp", listenAddr)
    if err != nil {
        log.Fatalf("Failed to bind: %v", err)
    }
    log.Printf("TCP proxy listening on %s → %s", listenAddr, targetAddr)

    for {
        clientConn, err := listener.Accept()
        if err != nil {
            log.Println("Accept failed:", err)
            continue
        }

        go func() {
            defer clientConn.Close()
            targetConn, err := net.Dial("tcp", targetAddr)
            if err != nil {
                log.Println("Dial failed:", err)
                return
            }
            defer targetConn.Close()

            go io.Copy(targetConn, clientConn)
            io.Copy(clientConn, targetConn)
        }()
    }
}
