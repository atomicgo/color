package color

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// openPty opens a pseudo terminal and returns both of its ends.
func openPty() (master, slave *os.File, err error) {
	master, err = os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}

	fd := int(master.Fd())

	err = unix.IoctlSetInt(fd, unix.TIOCPTYGRANT, 0)
	if err == nil {
		err = unix.IoctlSetInt(fd, unix.TIOCPTYUNLK, 0)
	}

	// The slave of the master with minor number n is /dev/ttysNNN. The
	// kernel builds the name the same way for TIOCPTYGNAME, which needs a
	// pointer argument that x/sys/unix has no call for.
	var st unix.Stat_t
	if err == nil {
		err = unix.Fstat(fd, &st)
	}

	if err == nil {
		minor := unix.Minor(uint64(st.Rdev)) //nolint:gosec // a device number is not negative.
		slave, err = os.OpenFile(fmt.Sprintf("/dev/ttys%03d", minor), os.O_RDWR|unix.O_NOCTTY, 0)
	}

	if err != nil {
		return nil, nil, errors.Join(err, master.Close())
	}

	return master, slave, nil
}
