// SiYuan - https://github.com/siyuan-note/siyuan
// Copyright (c) 2020-present, b3log.org
// SPDX-License-Identifier: AGPL-3.0-or-later

package model

import (
	"os"
	"testing"

	"github.com/siyuan-note/siyuan/kernel/util"
)

// TestMain 隔离开发者真实的用户配置目录：本机启用的 Tailscale 会让 S3/WebDAV 同步默认经内嵌节点拨号。
func TestMain(m *testing.M) {
	oldHome := util.HomeDir
	home, err := os.MkdirTemp("", "siyuan-model-home-")
	if err != nil {
		panic(err)
	}
	util.HomeDir = home
	code := m.Run()
	util.HomeDir = oldHome
	_ = os.RemoveAll(home)
	os.Exit(code)
}
