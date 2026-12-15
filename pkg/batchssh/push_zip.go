package batchssh

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"

	"github.com/windvalley/gossh/pkg/log"
)

func (c *Client) pushZipFile(
	ftpC *sftp.Client,
	srcZipFile, srcFileName, dstDir, host string,
	allowOverwrite bool,
) (*sftp.File, error) {
	homeDir := os.Getenv("HOME")
	if strings.HasPrefix(srcZipFile, "~/") {
		srcZipFile = strings.Replace(srcZipFile, "~", homeDir, 1)
	}

	srcZip, err := os.Open(srcZipFile)
	if err != nil {
		return nil, err
	}
	defer srcZip.Close()

	srcZipStat, err := srcZip.Stat()
	if err != nil {
		return nil, err
	}

	srcZipFileName := filepath.Base(srcZipFile)
	dstZipFile := path.Join(dstDir, srcZipFileName)

	dstFile := path.Join(dstDir, srcFileName)

	if !allowOverwrite {
		err = checkAllowOverWrite(ftpC, host, dstFile)
		if err != nil {
			return nil, err
		}
	}

	file, err := ftpC.Create(dstZipFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("dest dir '%s' not exist", dstDir)
		}

		if err, ok := err.(*sftp.StatusError); ok && err.Code == uint32(sftp.ErrSshFxPermissionDenied) {
			return nil, fmt.Errorf("no permission to write to dest dir '%s'", dstDir)
		}

		return nil, err
	}

	_, err = io.Copy(file, c.trackReader(srcZip, host, srcFileName+" (zip)", srcZipStat.Size()))
	if err != nil {
		file.Close()
		return nil, err
	}

	log.Debugf("%s: zip file '%s' pushed", host, srcZipFile)

	return file, nil
}
