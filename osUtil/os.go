package osUtil

import (
	"embed"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/liserjrqlxue/goUtil/simpleUtil"
)

func Hostname() string {
	return simpleUtil.HandleError(os.Hostname())
}

func Create(fileName string) (file *os.File) {
	switch fileName {
	case "-":
		file = os.Stdout
	default:
		var err error
		file, err = os.Create(fileName)
		simpleUtil.CheckErr(err)
	}
	return
}

func Write(file *os.File, b []byte) int {
	var n, err = file.Write(b)
	simpleUtil.CheckErr(err)
	return n
}

func WriteClose(file *os.File, b []byte) int {
	defer simpleUtil.DeferClose(file)
	var n, err = file.Write(b)
	simpleUtil.CheckErr(err)
	return n
}

// Open '-' as os.Stdin, others as file and check err
func Open(fileName string) (file *os.File) {
	switch fileName {
	case "-":
		file = os.Stdin
	default:
		var err error
		file, err = os.Open(fileName)
		simpleUtil.CheckErr(err)
	}
	return
}

func OpenFS(fileName, dirName string, fs embed.FS) fs.File {
	var path = filepath.Join(dirName, fileName)
	if FileExists(path) {
		return Open(path)
	} else {
		file, err := fs.Open(fileName)
		simpleUtil.CheckErr(err)
		return file
	}
}

// FileExists check if a file exists and is not a directory
func FileExists(fileName string) bool {
	info, err := os.Stat(fileName)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// check if a file is exists and empty
func FileEmpty(fileName string) bool {
	info, err := os.Stat(fileName)
	if os.IsNotExist(err) {
		return false
	}
	if info.Size() == 0 {
		return true
	}
	return false
}

func CopyFile(dst, src string) (err error) {
	r, err := os.Open(src)
	if err != nil {
		return
	}
	defer simpleUtil.DeferClose(r)

	w, err := os.Create(dst)
	if err != nil {
		return
	}
	defer simpleUtil.DeferClose(w)

	n, err := io.Copy(w, r)
	if err != nil {
		return
	}
	log.Printf("CopyFile %d bytes[%s -> %s]", n, src, dst)
	return w.Sync()
}

func Symlink(source, dest string) error {
	_, err := os.Stat(dest)
	if err == nil {
		readLink, err := os.Readlink(dest)
		if err != nil {
			log.Printf("%v\n", err)
		}
		if readLink != source {
			log.Printf("dest is not symlink of source:[%s]->[%s]vs[%s]\n", dest, readLink, source)
			err = os.Symlink(source, dest)
			if err != nil {
				log.Printf("%v\n", err)
			}
		} else {
			log.Printf("dest is symlink of source:[%s]->[%s]", dest, readLink)
		}
	} else if os.IsNotExist(err) {
		err = os.Symlink(source, dest)
		if err != nil {
			log.Printf("Error: Symlink[%s->%s] err:%v", source, dest, err)
		}
	} else {
		log.Printf("Error: dest[%s] stat err:%v", dest, err)
	}
	return nil
}

// ShouldSkipReprocess 检查源文件是否早于目标文件（需要重新处理）
// 如果dest不存在，返回false（需要处理）
// 如果source不存在，返回false（无法比较）
// 如果source修改时间早于dest，返回true（跳过处理）
// 其他情况返回false（需要处理）
func ShouldSkipReprocess(sourcePath, destPath string) (bool, error) {
	// 获取源文件信息
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		// 源文件不存在或无法访问，返回false（需要处理或报错）
		return false, err
	}

	// 获取目标文件信息
	destInfo, err := os.Stat(destPath)
	if err != nil {
		// 目标文件不存在，返回false（需要处理）
		if os.IsNotExist(err) {
			return false, nil
		}
		// 其他错误
		return false, err
	}

	// 比较修改时间
	sourceModTime := sourceInfo.ModTime()
	destModTime := destInfo.ModTime()

	// 源文件修改时间早于目标文件修改时间
	return sourceModTime.Before(destModTime), nil
}

// ShouldSkipReprocessWithThreshold 带时间阈值的版本，防止文件系统时间精度问题
// threshold 是容忍的时间差，比如1秒或2秒，避免因文件系统时间精度导致的误判
func ShouldSkipReprocessWithThreshold(sourcePath, destPath string, threshold time.Duration) (bool, error) {
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return false, err
	}

	destInfo, err := os.Stat(destPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	sourceModTime := sourceInfo.ModTime()
	destModTime := destInfo.ModTime()

	// 考虑时间阈值，当时间差小于阈值时视为同时修改
	timeDiff := sourceModTime.Sub(destModTime)

	// 如果源文件修改时间早于（目标文件修改时间 - 阈值），则返回true
	return timeDiff < -threshold, nil
}

// IsSourceNewerThanDest 更清晰的命名，检查源文件是否比目标文件新
// 如果源文件比目标文件新（或目标不存在），返回true（需要处理）
// 如果源文件比目标文件旧，返回false（跳过处理）
func IsSourceNewerThanDest(sourcePath, destPath string) (bool, error) {
	shouldReprocess, err := ShouldSkipReprocess(sourcePath, destPath)
	if err != nil {
		return true, err
	}
	// ShouldReprocess返回true表示源文件早于目标文件（跳过）
	// 所以这里取反，表示需要处理的情况
	return !shouldReprocess, nil
}
