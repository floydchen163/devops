import React, { useEffect, useRef, useState, useCallback } from 'react';
import { Terminal } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';
import { WebLinksAddon } from 'xterm-addon-web-links';
import 'xterm/css/xterm.css';
import { goLogin } from '../../globalLib';
import Base64 from 'base64-js';
import Message from './Message';
import FileManager from './FileManager';
import './Terminal.css';

let resizeTimer = null;

function TermDialog(props) {
  const containerName = props.match.params.containerName;
  const nodeName = props.match.params.nodeName;
  const containerId = props.match.params.containerId;

  const terminalRef = useRef(null);
  const xtermRef = useRef(null);
  const fitAddonRef = useRef(null);
  const socketRef = useRef(null);
  const [fileManagerVisible, setFileManagerVisible] = useState(false);

  const sendResize = useCallback(() => {
    if (!socketRef.current || socketRef.current.readyState !== WebSocket.OPEN) return;
    if (!xtermRef.current) return;
    const cols = xtermRef.current.cols;
    const rows = xtermRef.current.rows;
    if (cols && rows) {
      socketRef.current.send(Message.resize(cols, rows));
    }
  }, []);

  const connect = useCallback(() => {
    const prefix = window.location.protocol === 'https:' ? 'wss' : 'ws';
    let basePath = '';
    const currentPath = window.location.pathname;
    if (currentPath.includes('/devops')) {
      const pathSegments = currentPath.split('/');
      if (pathSegments.length > 1 && pathSegments[1] === 'devops') {
        basePath = '/devops';
      }
    }

    let url = `${prefix}://${window.location.host}${basePath}/ops/shell/${containerId}`;
    let token = {};
    let tokenStr = localStorage.getItem('token');
    if (tokenStr === undefined || tokenStr == null) {
      goLogin();
      return;
    }
    try {
      token = JSON.parse(tokenStr);
    } catch (e) {
      goLogin();
      return;
    }

    let Authorization = encodeURIComponent(token.data.Authorization);
    let socket = new WebSocket(url, Authorization);
    socket.binaryType = 'arraybuffer';

    socket.onopen = () => {
      xtermRef.current.loadAddon(new WebLinksAddon());
      xtermRef.current.focus();
      fitAddonRef.current.fit();
      sendResize();
    };

    socket.onerror = (err) => {
      console.error('WebSocket error:', err);
    };

    socket.onmessage = (evt) => {
      try {
        let d = evt.data;
        if (typeof d === 'string') {
          let msg;
          try {
            msg = JSON.parse(d);
          } catch (e) {
            // Legacy raw data fallback
            xtermRef.current.write(d);
            return;
          }
          if (msg.type === 'data' && msg.content) {
            // Decode base64 from server using TextDecoder for proper UTF-8 handling
            try {
              const binaryStr = atob(msg.content);
              const bytes = new Uint8Array(binaryStr.length);
              for (let i = 0; i < binaryStr.length; i++) {
                bytes[i] = binaryStr.charCodeAt(i);
              }
              const decoded = new TextDecoder('utf-8').decode(bytes);
              xtermRef.current.write(decoded);
            } catch (e) {
              // Fallback: try raw atob result
              xtermRef.current.write(atob(msg.content));
            }
          }
        }
      } catch (e) {
        console.error('onmessage error:', e);
      }
    };

    socket.onclose = (evt) => {
      if (evt.code !== 1000) {
        xtermRef.current.writeln(`\r\nConnection closed (code: ${evt.code})`);
      }
    };

    socketRef.current = socket;
  }, [containerId, sendResize]);

  useEffect(() => {
    // Initialize xterm
    const xterm = new Terminal({
      fontFamily: 'Menlo, Monaco, "Courier New", monospace',
      fontWeight: 400,
      fontSize: 14,
      rows: 32,
      rendererType: 'canvas',
      cursorStyle: 'underline',
      cursorBlink: true,
      theme: {
        background: '#1b1b1b',
        foreground: '#cccccc',
        cursor: '#cccccc',
      },
      windowsMode: true,
    });
    xtermRef.current = xterm;

    const fitAddon = new FitAddon();
    fitAddonRef.current = fitAddon;
    xterm.loadAddon(fitAddon);
    xterm.open(terminalRef.current);
    fitAddon.fit();

    connect();

    xterm.onData((data) => {
      if (!socketRef.current || socketRef.current.readyState !== WebSocket.OPEN) return;
      // Convert to base64 and send as JSON data frame
      const bytes = new TextEncoder().encode(data);
      const base64 = Base64.fromByteArray(bytes);
      socketRef.current.send(Message.data(base64));
    });

    // Resize handling
    const handleResize = () => {
      if (resizeTimer) clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => {
        if (fitAddonRef.current) {
          fitAddonRef.current.fit();
          sendResize();
        }
      }, 300);
    };

    // Also send resize after fit
    xterm.onResize(() => {
      sendResize();
    });

    window.addEventListener('resize', handleResize);

    // beforeunload warning
    const handleBeforeUnload = (e) => {
      e.preventDefault();
      e.returnValue = '';
    };
    window.addEventListener('beforeunload', handleBeforeUnload);

    return () => {
      window.removeEventListener('resize', handleResize);
      window.removeEventListener('beforeunload', handleBeforeUnload);
      if (resizeTimer) clearTimeout(resizeTimer);
      if (socketRef.current) {
        socketRef.current.close();
      }
      xterm.dispose();
    };
  }, [connect, sendResize]);

  const handleRefresh = () => {
    if (socketRef.current) {
      socketRef.current.close();
    }
    if (xtermRef.current) {
      xtermRef.current.clear();
    }
    connect();
  };

  const handleClose = () => {
    if (socketRef.current) {
      socketRef.current.close();
      socketRef.current = null;
    }
    if (xtermRef.current) {
      xtermRef.current.dispose();
      xtermRef.current = null;
    }
    window.history.back();
  };

  return (
    <div className="terminal-container">
      <div className="terminal-header">
        <span className="header-info">
          节点: {nodeName} &nbsp; 容器: {containerName}
        </span>
        <span className="header-close" onClick={handleClose} title="关闭">
          &times;
        </span>
      </div>
      <div className="terminal-wrapper">
        <div className="terminal-toolbar">
          <button
            className="toolbar-btn"
            title="文件管理"
            onClick={() => setFileManagerVisible(!fileManagerVisible)}
          >
            <svg width="16" height="16" viewBox="0 0 16 16" fill="currentColor">
              <path d="M1.5 2.5A.5.5 0 0 1 2 2h4l1.5 2H14a.5.5 0 0 1 .5.5v8a.5.5 0 0 1-.5.5H2a.5.5 0 0 1-.5-.5v-10z" />
            </svg>
          </button>
          <button className="toolbar-btn" title="刷新" onClick={handleRefresh}>
            <svg width="16" height="16" viewBox="0 0 16 16" fill="currentColor">
              <path d="M8 2a6 6 0 1 0 6 6h-2a4 4 0 1 1-4-4V1L4 4l4 3V5a5 5 0 0 1 5 5h-2a3 3 0 0 0-3-3V2z" />
            </svg>
          </button>
        </div>
        <div ref={terminalRef} className="terminal-xterm-container" />
      </div>
      <FileManager
        visible={fileManagerVisible}
        containerId={containerId}
        onClose={() => setFileManagerVisible(false)}
      />
    </div>
  );
}

export default TermDialog;
