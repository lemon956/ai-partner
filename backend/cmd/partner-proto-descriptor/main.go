package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
)

// 将协议描述转换为运行时可用的描述信息，避免每次调用模型时重新解析源文件。
func main() {
	input := flag.String("input", "", "protoc --include_imports --descriptor_set_out 产生的文件")
	output := flag.String("output", "", "写入 JSON 文件；不填则写到标准输出")
	flag.Parse()
	fail := func(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }
	if *input == "" {
		fail("请指定 --input 描述符文件")
	}
	file, err := os.Open(*input)
	if err != nil {
		fail("无法打开描述符文件")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, (512<<10)+1))
	if err != nil || len(raw) > 512<<10 {
		fail("描述符读取失败或超过 512 KiB")
	}
	var set descriptorpb.FileDescriptorSet
	if proto.Unmarshal(raw, &set) != nil || len(set.File) == 0 {
		fail("不是有效的二进制 FileDescriptorSet")
	}
	if _, err := protodesc.NewFiles(&set); err != nil {
		fail("描述符定义或导入依赖不完整；请使用 --include_imports")
	}
	encoded, err := (protojson.MarshalOptions{Indent: "  "}).Marshal(&set)
	if err != nil || len(encoded) > 512<<10 {
		fail("描述符 JSON 生成失败或超过 512 KiB 配置预算")
	}
	encoded = append(encoded, '\n')
	if *output != "" {
		if os.WriteFile(*output, encoded, 0600) != nil {
			fail("无法写入 JSON 描述符")
		}
		return
	}
	if _, err := os.Stdout.Write(encoded); err != nil {
		fail("无法输出 JSON 描述符")
	}
}
