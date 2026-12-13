package color

import (
	"errors"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

// openPty opens a pseudo terminal and returns both of its ends.
func openPty() (master, slave *os.File, err error) {
	master, err = os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}

	fd := int(master.Fd())

	n, err := unix.IoctlGetUint32(fd, unix.TIOCGPTN)
	if err == nil {
		err = unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0)
	}

	if err == nil {
		slave, err = os.OpenFile("/dev/pts/"+strconv.FormatUint(uint64(n), 10), os.O_RDWR|unix.O_NOCTTY, 0)
	}

	if err != nil {
		return nil, nil, errors.Join(err, master.Close())
	}

	return master, slave, nil
}
