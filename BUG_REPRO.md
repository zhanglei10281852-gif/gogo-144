# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

有一份剧目一做安全检查就崩。batten check -show loner 没有打出任何报告，而是 panic: runtime error: invalid memory address or nil pointer dereference，signal 0xc0000005 addr=0x8，栈从上往下是 batten/internal/safety.sameZone 在 safety.go:164、batten/internal/safety.interlockRule 在 safety.go:178、batten/internal/safety.Check 在 safety.go:102、batten/internal/cli.runCheck 在 cli.go:287、batten/internal/cli.Run 在 cli.go:117、main.main 在 cmd/batten/main.go:13，退出码 2。别的命令对同一份剧目全都好：batten plot -show loner 正常打出三支吊杆，末尾还写着 zone midstage LX1 LX2 和 not interlocked: PIT；batten cues -show loner 正常打出四条提示、全长 25.00 s，其中 610 是 oncue 600+2.0，也就是 600 还在走的时候就被喊了；batten timeline、batten steps、batten report、batten trace、batten source 都正常。换别的剧目也全都好：batten check -show flyout 是 verdict clear 退出码 0，batten check -show heavy 正常报出 TR1 超载，batten check -show deadhang、-show sprint、-show creep、-show transform 都正常出报告。loner 与别的剧目的区别就在它的台面上有一支 PIT（乐池升降台），脚本里只写了 ZONE midstage LX1 LX2，没有把 PIT 写进任何分区——乐池升降台在台唇外面，本来就和台上的吊杆不共用空间，所以它可以和吊杆同时动，脚本正是这么排的。互锁检查本来是全套规则里最要紧的一条：两支共用台上空间的吊杆同时动是会撞在一起的，现在恰恰是这条规则自己倒了下去，整份剧目一条findings 都看不到。先不要修改代码。请调查为什么这份剧目的安全检查会空指针崩溃，给出可核验证据、完整因果链，并定位具体 Go 文件和符号。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-144
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-144.git
- parent SHA：21b46fd0e7ef947ba63e42b97bf118e497d77154

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-144.git bug-repro
cd bug-repro
git checkout --detach 21b46fd0e7ef947ba63e42b97bf118e497d77154
go test -timeout=120s -count=1 -v ./internal/safety -run "^TestHoistsOutsideEveryZone$"
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s -count=1 -v ./internal/safety -run "^TestHoistsOutsideEveryZone$"
=== RUN   TestHoistsOutsideEveryZone
--- FAIL: TestHoistsOutsideEveryZone (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x8 pc=0x511d92]

goroutine 6 [running]:
testing.tRunner.func1.2({0x530320, 0x657860})
	/usr/local/go/src/testing/testing.go:1631 +0x24a
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x377
panic({0x530320?, 0x657860?})
	/usr/local/go/src/runtime/panic.go:770 +0x132
batten/internal/safety.sameZone(...)
	/app/internal/safety/safety.go:164
batten/internal/safety.interlockRule(0xc00006e230, 0xc00006e1e0)
	/app/internal/safety/safety.go:178 +0x3f2
batten/internal/safety.Check(0xc00006e230, 0xc00006e1e0)
	/app/internal/safety/safety.go:102 +0x32f
batten/internal/safety.check(0xc00011c4e0, {0x56049c, 0x1c3})
	/app/internal/safety/safety_test.go:42 +0x19c
batten/internal/safety.TestHoistsOutsideEveryZone(0xc00011c4e0)
	/app/internal/safety/unzoned_test.go:14 +0x36
testing.tRunner(0xc00011c4e0, 0x5612a0)
	/usr/local/go/src/testing/testing.go:1689 +0xfb
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x390
FAIL	batten/internal/safety	0.006s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s -count=1 -v ./internal/safety -run "^TestHoistsOutsideEveryZone$"
=== RUN   TestHoistsOutsideEveryZone
--- FAIL: TestHoistsOutsideEveryZone (0.01s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x8 pc=0x117ec0]

goroutine 3 [running]:
testing.tRunner.func1.2({0x136220, 0x263940})
	/usr/local/go/src/testing/testing.go:1631 +0x1c4
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x33c
panic({0x136220?, 0x263940?})
	/usr/local/go/src/runtime/panic.go:770 +0x124
batten/internal/safety.sameZone(...)
	/app/internal/safety/safety.go:164
batten/internal/safety.interlockRule(0x4000072190, 0x4000072140)
	/app/internal/safety/safety.go:178 +0x2e0
batten/internal/safety.Check(0x4000072190, 0x4000072140)
	/app/internal/safety/safety.go:102 +0x2a4
batten/internal/safety.check(0x40001361a0, {0x1663e6, 0x1c3})
	/app/internal/safety/safety_test.go:42 +0x130
batten/internal/safety.TestHoistsOutsideEveryZone(0x40001361a0)
	/app/internal/safety/unzoned_test.go:14 +0x34
testing.tRunner(0x40001361a0, 0x1671a8)
	/usr/local/go/src/testing/testing.go:1689 +0xec
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x318
FAIL	batten/internal/safety	0.157s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定位 internal/safety/safety.go 的 sameZone，说明它取了两支吊杆各自的互锁分区之后直接比较分区名，少了对返回值为 nil 的判断；说明 rig.ZoneOf 的约定就是这支吊杆不在任何分区里时返回 nil（它先在 zoneOf 这张表里找分区名，找不到就返回 nil），返回类型是 *Zone，所以调用方必须自己判断；说明触发条件是互锁检查拿一支不在任何分区里的吊杆去和别人比：interlockRule 只在两段移动属于不同吊杆且时间上真的重叠时才调 sameZone，所以崩溃还要求那支落单的吊杆和别人同时动，loner 里 610 用 ONCUE 600 AFTER 2.0 让 LX1 在 PIT 还在走的时候起步，正好满足；说明栈的层次是 sameZone 在 safety.go:164、interlockRule 在 safety.go:178、Check 在 safety.go:102、cli.runCheck 在 cli.go:287；说明为什么只有 check 这条命令崩（它是唯一调用 safety.Check 的命令，plot 只用 rig，cues、timeline、steps、report、trace 只用 plan 与 sheet，其中 plot 甚至正确地打出了 not interlocked: PIT，说明落单这件事系统本来就知道），也就是说崩溃与剧目内容无关，只与有没有落单的吊杆参与一次时间重叠有关；说明为什么别的剧目不崩（flyout、transform、creep、heavy、deadhang、sprint 的脚本把每一支吊杆都写进了某个分区，所以两边都拿得到分区）；说明退出码 2 是 Go 运行时 panic 的退出码，恰好和这个工具表示发现了问题的退出码相同，脚本化调用看起来像是正常报了问题；说明正确行为是让落单的吊杆和谁都不共用空间：互锁规则对它一句话不说，而行程、速度、载荷、同一支吊杆的重叠、停放高度这些规则照旧适用于它；有可核验证据且目标仓库零改动；本题的校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成，结论可用同一环境复核。
