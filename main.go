package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

const (
	dkiocGetBlockSize  = 0x40046418 // DKIOCGETBLOCKSIZE
	dkiocGetBlockCount = 0x40086419 // DKIOCGETBLOCKCOUNT
)

func main() {
	args := os.Args
	if len(args) < 2 {
		log.Fatal("invalid arguments. usage: zf [disk_id...].\n")
	}

	for _, disk := range args[1:] {
		if err := zf(disk); err != nil {
			log.Fatalf("something went wrong while zero-filling disk %s. err: %s", disk, err)
		}
	}
}

func zf(disk string) error {
	log.Printf("starting zero-filling for disk %s...", disk)

	diskFile := fmt.Sprintf("/dev/r%s", disk)
	log.Printf("opening disk file at %s...", diskFile)

	file, err := os.OpenFile(diskFile, os.O_WRONLY, 000)
	if err != nil {
		return err
	}

	defer func() {
		if err := file.Close(); err != nil {
			log.Fatalf("could not close %s. err: %s", diskFile, err)
		}
	}()

	blockSize, blockCount, err := getDiskBlockSizeAndCount(int(file.Fd()))
	if err != nil {
		return err
	}

	if err := printDiskContext(file, blockSize, blockCount); err != nil {
		return err
	}

	if !confirmExecution() {
		return errors.New("execution was halted")
	}

	chunkBlocks := max(1, (16*1024*1024)/blockSize)
	zeros := make([]byte, blockSize*chunkBlocks)

	for i, remaining := 0, blockCount; remaining > 0; {
		blocksToWrite := min(remaining, chunkBlocks)
		bytesToWrite := blocksToWrite * blockSize

		n, err := file.Write(zeros[:bytesToWrite])
		if err != nil {
			return fmt.Errorf("writing to %s failed with %d blocks remaining: %w", diskFile, remaining, err)
		}

		if n != bytesToWrite {
			return fmt.Errorf("short write on %s: wrote %d of %d bytes", diskFile, n, bytesToWrite)
		}

		remaining -= blocksToWrite
		i++

		if i%5 == 0 || remaining == 0 {
			pct := float64(blockCount-remaining) / float64(blockCount) * 100
			fmt.Printf("\rProgress: %.1f%% (%d blocks pending)   ", pct, remaining)
		}
	}

	fmt.Println()

	if err := file.Sync(); err != nil {
		return fmt.Errorf("failed to flush writes to %s: %w", diskFile, err)
	}

	return nil
}

func getDiskBlockSizeAndCount(fd int) (int, int, error) {
	blockSize, err := unix.IoctlGetInt(fd, dkiocGetBlockSize)
	if err != nil {
		return 0, 0, err
	}

	blockCount, err := unix.IoctlGetInt(fd, dkiocGetBlockCount)
	if err != nil {
		return 0, 0, err
	}

	if blockSize <= 0 || blockCount <= 0 {
		return 0, 0, fmt.Errorf("invalid disk geometry reported: %d blocks x %d bytes", blockCount, blockSize)
	}

	return blockSize, blockCount, nil
}

func printDiskContext(diskFile *os.File, blockSize, blockCount int) error {
	fi, err := diskFile.Stat()
	if err != nil {
		return err
	}

	fmt.Printf("Target Name:   %s\n", fi.Name())
	fmt.Printf("Device Mode:   %s\n", fi.Mode().String())
	fmt.Printf("Is Regular:    %v (false = raw hardware/special device)\n", fi.Mode().IsRegular())
	fmt.Printf("Last Modified: %s\n", fi.ModTime().Format(time.RFC3339))

	sizeBytes := fi.Size()
	if sizeBytes == 0 {
		if blockSize > 0 {
			fmt.Printf("Geometry:      %d blocks x %d bytes/block\n", blockCount, blockSize)
		}

		sizeBytes = int64(blockSize) * int64(blockCount)
	}

	sizeGB := float64(sizeBytes) / (1000 * 1000 * 1000)  // Decimal GB (drive manufacturer standard)
	sizeGiB := float64(sizeBytes) / (1024 * 1024 * 1024) // Binary GiB (OS standard)

	fmt.Printf("Total Size:    %d bytes (%.2f GB / %.2f GiB)\n", sizeBytes, sizeGB, sizeGiB)

	return nil
}

func confirmExecution() bool {
	fmt.Println("this is a destructive action and will overwrite the disk with zeros. are you sure? [y/n]")

	var res string
	n, _ := fmt.Scanln(&res)

	return n == 1 && res == "y"
}
