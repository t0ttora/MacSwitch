#!/usr/bin/env python3
"""Mock MacSwitch Windows server for local testing on macOS.

Usage: python3 mock_server.py [--send-events] [--duration N]
Listens on UDP/TCP 47321, replies to discovery, accepts one client,
sends Mode(1), optionally emits test events, and keeps the link open.
"""
import argparse
import socket
import struct
import threading
import time

PORT = 47321
DISCOVER = b"MACSWITCH/1 DISCOVER\n"


def udp_loop(stop):
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
    s.bind(("0.0.0.0", PORT))
    s.settimeout(0.5)
    print("mock: UDP listening", flush=True)
    while not stop.is_set():
        try:
            data, addr = s.recvfrom(512)
        except socket.timeout:
            continue
        except OSError:
            break
        if data.strip().startswith(b"MACSWITCH/1 DISCOVER"):
            reply = b"MACSWITCH/1 TestWin %d\n" % PORT
            s.sendto(reply, addr)
            print("mock: discovery from", addr, flush=True)
    s.close()


def event_key(down, scan, ext=False):
    return bytes([1, (1 if down else 0) | (2 if ext else 0), scan])


def event_move(dx, dy):
    return struct.pack("<BBhh", 2, 0, dx, dy)[:1] + struct.pack("<Bhh", 2, dx, dy) if False else bytes([2]) + struct.pack("<hh", dx, dy)


def event_button(btn, down):
    return bytes([3, btn, 1 if down else 0])


def event_mode(active):
    return bytes([6, 1 if active else 0])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--send-events", action="store_true")
    ap.add_argument("--send-keys", action="store_true")
    ap.add_argument("--duration", type=float, default=30)
    args = ap.parse_args()

    stop = threading.Event()
    t = threading.Thread(target=udp_loop, args=(stop,), daemon=True)
    t.start()

    srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind(("0.0.0.0", PORT))
    srv.listen(4)
    srv.settimeout(0.5)
    print("mock: TCP listening", flush=True)
    start = time.time()
    while time.time() - start < args.duration and not stop.is_set():
        try:
            conn, addr = srv.accept()
        except socket.timeout:
            continue
        print("mock: client connected", addr, flush=True)
        conn.settimeout(2.0)
        try:
            hello = b""
            while not hello.endswith(b"\n"):
                chunk = conn.recv(1)
                if not chunk:
                    break
                hello += chunk
            print("mock: hello", hello, flush=True)
            conn.sendall(b"MACSWITCH/1 OK TestWin\n")
            conn.sendall(bytes([5]) + event_mode(False))
            time.sleep(0.3)
            conn.sendall(bytes([5]) + event_mode(True))
            if args.send_events:
                time.sleep(0.5)
                # small mouse move and back
                conn.sendall(bytes([2]) + struct.pack("<hh", 40, 0))
                time.sleep(0.15)
                conn.sendall(bytes([2]) + struct.pack("<hh", -40, 0))
            if args.send_keys:
                time.sleep(0.5)
                for scan in (0x1E, 0x30):  # physical A, B
                    conn.sendall(event_key(True, scan))
                    time.sleep(0.03)
                    conn.sendall(event_key(False, scan))
                    time.sleep(0.03)
            while time.time() - start < args.duration:
                conn.settimeout(1.0)
                try:
                    data = conn.recv(1024)
                    if not data:
                        print("mock: client closed", flush=True)
                        break
                except socket.timeout:
                    continue
        except Exception as e:
            print("mock: error", e, flush=True)
        finally:
            try:
                conn.close()
            except Exception:
                pass
            print("mock: connection closed", flush=True)
            break
    stop.set()
    srv.close()
    print("mock: done", flush=True)


if __name__ == "__main__":
    main()
