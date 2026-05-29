import React, { useState, useEffect, useRef, useCallback } from 'react';
import { Drawer, Table, Button, Input, Dialog, Message, Progress } from '@alifd/next';
import { request } from '../../globalLib';
import './Terminal.css';

const { Column } = Table;

function FileManager({ visible, containerId, onClose }) {
  const [currentPath, setCurrentPath] = useState('/');
  const [pathInput, setPathInput] = useState('/');
  const [dataSource, setDataSource] = useState([]);
  const [loading, setLoading] = useState(false);
  const [selectedRowKeys, setSelectedRowKeys] = useState([]);
  const [progress, setProgress] = useState({ visible: false, percent: 0, fileName: '', type: '' });
  const fileInputRef = useRef(null);

  const getToken = () => {
    let token = {};
    let tokenStr = localStorage.getItem('token');
    try {
      token = JSON.parse(tokenStr);
    } catch (e) {
      return null;
    }
    return token;
  };

  const fetchFiles = useCallback((dir) => {
    setLoading(true);
    request({
      type: 'POST',
      url: `ops/container/${containerId}/ls`,
      data: { dir },
      dataType: 'json',
      success: (res) => {
        if (res.success) {
          let files = res.data || [];
          if (dir !== '/') {
            const parentPath = dir.substring(0, dir.lastIndexOf('/')) || '/';
            files = [
              { name: '..', path: parentPath, isDir: true, isLink: false, size: 0, modTime: '', mode: '' },
              ...files,
            ];
          }
          files.sort((a, b) => {
            if (a.isDir !== b.isDir) return a.isDir ? -1 : 1;
            return a.name.localeCompare(b.name);
          });
          setDataSource(files);
        } else {
          Message.error(res.msg || '获取文件列表失败');
        }
      },
      error: (err) => {
        Message.error('获取文件列表失败');
      },
      complete: () => {
        setLoading(false);
      },
    });
  }, [containerId]);

  useEffect(() => {
    if (visible) {
      fetchFiles(currentPath);
      setPathInput(currentPath);
    }
  }, [visible, currentPath, fetchFiles]);

  const navigateTo = (path) => {
    setCurrentPath(path);
    setSelectedRowKeys([]);
  };

  const handlePathSubmit = () => {
    navigateTo(pathInput);
  };

  const handleRefresh = () => {
    fetchFiles(currentPath);
    setSelectedRowKeys([]);
  };

  const handleRowClick = (record) => {
    if (record.isDir) {
      let newPath;
      if (record.name === '..') {
        newPath = record.path;
      } else {
        newPath = currentPath === '/' ? `/${record.name}` : `${currentPath}/${record.name}`;
      }
      navigateTo(newPath);
    }
  };

  const handleDownload = (record) => {
    if (record.isDir) return;
    const token = getToken();
    if (!token) return;

    const filePath = currentPath === '/' ? `/${record.name}` : `${currentPath}/${record.name}`;
    const basePath = window.location.pathname.includes('/devops') ? '/devops' : '';
    const url = `${basePath}/ops/container/${containerId}/download?file=${encodeURIComponent(filePath)}`;

    setProgress({ visible: true, percent: 0, fileName: record.name, type: 'download' });

    const xhr = new XMLHttpRequest();
    xhr.open('GET', url);
    xhr.responseType = 'blob';
    xhr.setRequestHeader('Authorization', token.data.Authorization);
    xhr.setRequestHeader('LoginTime', token.data.LoginTime);

    xhr.onprogress = (e) => {
      if (e.lengthComputable) {
        const pct = Math.round((e.loaded / e.total) * 100);
        setProgress({ visible: true, percent: pct, fileName: record.name, type: 'download' });
      }
    };

    xhr.onload = () => {
      setProgress({ visible: false, percent: 0, fileName: '', type: '' });
      if (xhr.status === 200) {
        const blob = xhr.response;
        const a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = record.name;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(a.href);
      } else {
        Message.error('下载失败');
      }
    };

    xhr.onerror = () => {
      setProgress({ visible: false, percent: 0, fileName: '', type: '' });
      Message.error('下载失败');
    };

    xhr.send();
  };

  const handleDelete = (record) => {
    const filePath = currentPath === '/' ? `/${record.name}` : `${currentPath}/${record.name}`;
    Dialog.confirm({
      title: '确认删除',
      content: `确定要删除 ${record.name} 吗？此操作不可撤销。`,
      onOk: () => {
        request({
          type: 'POST',
          url: `ops/container/${containerId}/rm`,
          data: { file: filePath },
          dataType: 'json',
          success: (res) => {
            if (res.success) {
              Message.success('删除成功');
              fetchFiles(currentPath);
            } else {
              Message.error(res.msg || '删除失败');
            }
          },
          error: () => {
            Message.error('删除失败');
          },
        });
      },
    });
  };

  const handleRename = (record) => {
    const oldPath = currentPath === '/' ? `/${record.name}` : `${currentPath}/${record.name}`;
    Dialog.confirm({
      title: '重命名',
      content: (
        <div>
          <p>请输入新名称:</p>
          <Input id="rename-input" defaultValue={record.name} style={{ width: '100%', marginTop: 8 }} />
        </div>
      ),
      onOk: () => {
        const input = document.getElementById('rename-input');
        const newName = input ? input.value.trim() : '';
        if (!newName || newName === record.name) return;

        const newPath = currentPath === '/' ? `/${newName}` : `${currentPath}/${newName}`;
        const basePath = window.location.pathname.includes('/devops') ? '/devops' : '';

        request({
          type: 'POST',
          url: `${basePath}/ops/container/${containerId}/rename?oldName=${encodeURIComponent(oldPath)}&newName=${encodeURIComponent(newPath)}`,
          dataType: 'json',
          success: (res) => {
            if (res.success) {
              Message.success('重命名成功');
              fetchFiles(currentPath);
            } else {
              Message.error(res.msg || '重命名失败');
            }
          },
          error: () => {
            Message.error('重命名失败');
          },
        });
      },
    });
  };

  const handleMkdir = () => {
    Dialog.confirm({
      title: '新建目录',
      content: (
        <div>
          <p>请输入目录名:</p>
          <Input id="mkdir-input" style={{ width: '100%', marginTop: 8 }} />
        </div>
      ),
      onOk: () => {
        const input = document.getElementById('mkdir-input');
        const dirName = input ? input.value.trim() : '';
        if (!dirName) return;

        const newDir = currentPath === '/' ? `/${dirName}` : `${currentPath}/${dirName}`;
        const basePath = window.location.pathname.includes('/devops') ? '/devops' : '';

        request({
          type: 'POST',
          url: `${basePath}/ops/container/${containerId}/mkdir?dir=${encodeURIComponent(newDir)}`,
          dataType: 'json',
          success: (res) => {
            if (res.success) {
              Message.success('目录创建成功');
              fetchFiles(currentPath);
            } else {
              Message.error(res.msg || '创建目录失败');
            }
          },
          error: () => {
            Message.error('创建目录失败');
          },
        });
      },
    });
  };

  const handleUploadClick = () => {
    if (fileInputRef.current) {
      fileInputRef.current.click();
    }
  };

  const handleFileChange = (e) => {
    const file = e.target.files[0];
    if (!file) return;

    const token = getToken();
    if (!token) return;

    const formData = new FormData();
    formData.append('file', file);

    const basePath = window.location.pathname.includes('/devops') ? '/devops' : '';
    const url = `${basePath}/ops/container/${containerId}/upload?dir=${encodeURIComponent(currentPath)}`;

    setProgress({ visible: true, percent: 0, fileName: file.name, type: 'upload' });

    const xhr = new XMLHttpRequest();
    xhr.open('POST', url);
    xhr.setRequestHeader('Authorization', token.data.Authorization);
    xhr.setRequestHeader('LoginTime', token.data.LoginTime);

    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) {
        const pct = Math.round((e.loaded / e.total) * 100);
        setProgress({ visible: true, percent: pct, fileName: file.name, type: 'upload' });
      }
    };

    xhr.onload = () => {
      setProgress({ visible: false, percent: 0, fileName: '', type: '' });
      try {
        const res = JSON.parse(xhr.responseText);
        if (res.success) {
          Message.success(`${file.name} 上传成功`);
          fetchFiles(currentPath);
        } else {
          Message.error(res.msg || '上传失败');
        }
      } catch (err) {
        Message.error('上传失败');
      }
    };

    xhr.onerror = () => {
      setProgress({ visible: false, percent: 0, fileName: '', type: '' });
      Message.error('上传失败');
    };

    xhr.send(formData);
    e.target.value = '';
  };

  const formatSize = (bytes) => {
    if (bytes === 0) return '-';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return `${parseFloat((bytes / (k ** i)).toFixed(2))} ${sizes[i]}`;
  };

  return (
    <Drawer
      title="文件管理"
      visible={visible}
      onClose={onClose}
      width={700}
      placement="right"
    >
      <div className="file-manager-path-bar">
        <Input
          value={pathInput}
          onChange={(v) => setPathInput(v)}
          onPressEnter={handlePathSubmit}
          placeholder="输入路径后按回车"
          style={{ flex: 1 }}
        />
        <Button type="primary" onClick={handlePathSubmit}>
          跳转
        </Button>
        <Button onClick={handleRefresh}>刷新</Button>
      </div>
      <div className="file-manager-toolbar">
        <Button onClick={handleUploadClick}>上传文件</Button>
        <Button onClick={handleMkdir}>新建目录</Button>
        <input
          type="file"
          className="file-manager-upload-input"
          ref={fileInputRef}
          onChange={handleFileChange}
        />
      </div>
      {progress.visible && (
        <div className="file-manager-progress">
          <span className="file-manager-progress-text">
            {progress.type === 'upload' ? '上传' : '下载'} {progress.fileName} ({progress.percent}%)
          </span>
          <Progress percent={progress.percent} state={progress.percent === 100 ? 'success' : 'normal'} />
        </div>
      )}
      <Table
        dataSource={dataSource}
        loading={loading}
        primaryKey="path"
        onRowClick={handleRowClick}
        rowSelection={{
          selectedRowKeys,
          onChange: setSelectedRowKeys,
        }}
        locale={{ empty: '目录为空' }}
      >
        <Column
          title="名称"
          dataIndex="name"
          cell={(value, index, record) => (
            <span className="file-manager-name-cell" onClick={() => handleRowClick(record)}>
              <span className={record.isDir ? 'file-manager-dir-icon' : 'file-manager-file-icon'}>
                {record.isDir ? '[DIR]' : '[FILE]'}
              </span>
              {value}
            </span>
          )}
        />
        <Column
          title="大小"
          dataIndex="size"
          width={100}
          cell={(value, index, record) => (record.isDir ? '-' : formatSize(value))}
        />
        <Column title="修改时间" dataIndex="modTime" width={180} />
        <Column
          title="操作"
          width={150}
          cell={(value, index, record) => {
            if (record.name === '..') return null;
            return (
              <div style={{ display: 'flex', gap: 8 }}>
                {!record.isDir && (
                  <Button text size="small" onClick={(e) => { e.stopPropagation(); handleDownload(record); }}>
                    下载
                  </Button>
                )}
                <Button text size="small" onClick={(e) => { e.stopPropagation(); handleRename(record); }}>
                  重命名
                </Button>
                <Button text size="small" onClick={(e) => { e.stopPropagation(); handleDelete(record); }}>
                  删除
                </Button>
              </div>
            );
          }}
        />
      </Table>
    </Drawer>
  );
}

export default FileManager;
