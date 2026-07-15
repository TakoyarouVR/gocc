package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"path/filepath"

	"github.com/TakoyarouVR/gocc/internal/compiler"
	"github.com/TakoyarouVR/gocc/internal/writer"
)
// listFilesは指定ディレクトリ内のファイルパスを再帰的に取得する関数です
func listFiles(dir string) ([]string, error) {
	var files []string
	// Walk関数を使い、ディレクトリ全体を巡回
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// エラーが発生した場合はエラーを返す
			return err
		}
		// ディレクトリでなければ、.cファイルのみをコンパイル対象として追加
		if !info.IsDir() {
			if strings.HasSuffix(path, ".c") {
				files = append(files, path)
			}
		}
		return err
	})
	return files, err
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: gocc <input-dir>")
	}
	baseDir := os.Args[1]
	fileList, err := listFiles(baseDir)
	if err != nil {
		log.Fatal(err)
		return
	}

	for _, filePath := range fileList {
		bytes, err := os.ReadFile(filePath)
		if err != nil {
			log.Fatal(err)
			return
		}
		code := string(bytes)

		parser := new(compiler.Parser)
		path := strings.Split(filePath, "/")
		fileName := path[len(path)-1]
		parser.FileName = fileName
		parser.SetToken(compiler.Tokenize(code))
		parser.Parse()

		// アセンブリの前半部分を出力
		writer.Writeln(".intel_syntax noprefix")
		writer.Writeln(".globl main")

		compiler := new(compiler.Compiler)
		for _, c := range parser.Codes {
			if c != nil {
				compiler.Compile(c)
			} else {
				break
			}
		}

		base := strings.TrimSuffix(fileName, filepath.Ext(fileName))
		name := fmt.Sprintf("out/asm/%s.s", base)
		writer.Save(name)
		writer.Clear()	
	}
}
