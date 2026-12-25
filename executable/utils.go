package executable

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"

	"github.com/mattn/go-isatty"
)

func GetMemoryLimitInBytes() int64 {
	// 2 GB by default
	memoryLimitInBytes := int64(2*1024) * 1024 * 1024
	memoryLimitEnvVar := os.Getenv("EXECUTABLE_MEMORY_LIMIT_IN_MB")

	if memoryLimitEnvVar == "" {
		return memoryLimitInBytes
	}

	convertedMemoryLimitInMb, err := strconv.Atoi(memoryLimitEnvVar)

	// Panic if the variable is set but is not a number - should be notified
	if err != nil {
		panic("Codecrafters Internal Error - EXECUTABLE_MEMORY_LIMIT_IN_MB is not an integer")
	}

	if convertedMemoryLimitInMb < 0 {
		panic(fmt.Sprintf("Codecrafters Internal Error - EXECUTABLE_MEMORY_LIMIT_IN_MB is negative: %d", convertedMemoryLimitInMb))
	}

	return int64(convertedMemoryLimitInMb) * 1024 * 1024
}

// isTTY returns true if the object is a tty
func isTTY(o any) bool {
	file, ok := o.(*os.File)
	if !ok {
		return false
	}

	return isatty.IsTerminal(file.Fd())
}

// closeIfNotNil closes an io.Closer if it is not already closed
func closeIfNotNil(c io.Closer) error {
	v := reflect.ValueOf(c)

	if v.Kind() == reflect.Pointer && v.IsNil() {
		return nil
	}

	return c.Close()
}

// closeIfOpen closes an io.Closer if it is not already closed
func closeIfOpen(c io.Closer) error {
	err := c.Close()

	if err != nil && !errors.Is(err, os.ErrClosed) {
		return err
	}

	return nil
}

// closeAllWithCloserFunc makes best effort (attempts to close all even in case of error)
// to close all the io.Closer interfaces using the provided closer function.
func closeAllWithCloserFunc(closer func(io.Closer) error, streams ...io.Closer) error {
	var firstError error
	for _, stream := range streams {
		if err := closer(stream); err != nil && firstError == nil {
			firstError = err
		}
	}
	return firstError
}

// ResolveAbsolutePath resolves the path according to the following rules:
// 1. If executable is not found ('path' is neither in $PATH, nor found at the path specified) -> Error is returned
// 2. If the 'path' contains a slash, its absolute path is returned
// 3. If the 'path' does not contain a slash, it is searched for in PATH and its absolute path
func ResolveAbsolutePath(path string) (absolutePath string, err error) {
	executablePath, err := exec.LookPath(path)

	// exec.LookPath() failed: Try filepath.Abs()
	if err != nil {
		return filepath.Abs(path)
	}

	// No error: The executable was found
	// 1. If 'path' was a command, 'executablePath' is the absolute path of that command
	// 2. If 'path' was a relative path to the executable, 'executablePath' is the relative path to that executable
	// So, we convert the relative path to the absolute path
	return filepath.Abs(executablePath)
}
