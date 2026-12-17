package tcpserver

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
)

// ChunkSize is the size of one frame the service writes.
const ChunkSize = uint32(30000)

// MaxFrameSize is the size of the biggest frame the service reads. A peer
// that names a bigger frame does not get it: the size comes from the peer,
// so a single frame could otherwise ask for gigabytes of memory.
const MaxFrameSize = uint32(16 << 20)

// MaxMessageSize is the size of the biggest message the service assembles.
const MaxMessageSize = uint32(64 << 20)

// WriteMessage writes a message to the peer in the frames the agent reads.
//
// The frame carries four bytes of the size of the frame without the two
// counters, four bytes of the number of the frames and four bytes of the
// number of the frame, all of them big endian, and then the bytes of the
// frame itself.
func WriteMessage(conn net.Conn, data []byte) error {
	if len(data) == 0 {
		return errors.New("the message is empty")
	}
	totalChunks := (uint32(len(data)) / ChunkSize) + 1
	for currentChunk := uint32(0); currentChunk < totalChunks; currentChunk++ {
		var chunkData []byte
		if (currentChunk+1)*ChunkSize >= uint32(len(data)) {
			chunkData = data[currentChunk*ChunkSize:]
		} else {
			chunkData = data[currentChunk*ChunkSize : (currentChunk+1)*ChunkSize]
		}
		if err := binary.Write(conn, binary.BigEndian, uint32(len(chunkData)+8)); err != nil {
			return err
		}
		if err := binary.Write(conn, binary.BigEndian, totalChunks); err != nil {
			return err
		}
		if err := binary.Write(conn, binary.BigEndian, currentChunk); err != nil {
			return err
		}
		totalWritten := 0
		for totalWritten < len(chunkData) {
			written, err := conn.Write(chunkData[totalWritten:])
			if err != nil {
				return err
			}
			if written == 0 {
				return errors.New("the peer took no bytes")
			}
			totalWritten += written
		}
	}
	return nil
}

// ReadMessage reads one message from the peer, the frames of the message are
// joined back together.
func ReadMessage(conn net.Conn) ([]byte, error) {
	totalBytes := []byte{}
	for {
		sizeBytes, err := readXBytes(conn, 4)
		if err != nil {
			return nil, err
		}
		size := binary.BigEndian.Uint32(sizeBytes)
		if size == 0 {
			return nil, nil
		}
		if size < 8 {
			return nil, errors.New("the frame of the peer is too short")
		}
		if size > MaxFrameSize {
			return nil, errors.New("the frame of the peer is too big")
		}
		totalChunksBytes, err := readXBytes(conn, 4)
		if err != nil {
			return nil, err
		}
		totalChunks := binary.BigEndian.Uint32(totalChunksBytes)
		currentChunkBytes, err := readXBytes(conn, 4)
		if err != nil {
			return nil, err
		}
		currentChunk := binary.BigEndian.Uint32(currentChunkBytes)
		chunkBytes, err := readXBytes(conn, size-8)
		if err != nil {
			return nil, err
		}
		totalBytes = append(totalBytes, chunkBytes...)
		if uint32(len(totalBytes)) > MaxMessageSize {
			return nil, errors.New("the message of the peer is too big")
		}
		if currentChunk+1 >= totalChunks {
			return totalBytes, nil
		}
	}
}

// readXBytes reads exactly the number of bytes that are asked for.
func readXBytes(conn net.Conn, numOfBytes uint32) ([]byte, error) {
	readBuffer := make([]byte, numOfBytes)
	readSoFar, err := conn.Read(readBuffer)
	if err != nil {
		return nil, err
	}
	totalRead := uint32(readSoFar)
	for totalRead < numOfBytes {
		nextBuffer := make([]byte, numOfBytes-totalRead)
		readSoFar, err = conn.Read(nextBuffer)
		if err != nil {
			return nil, err
		}
		if readSoFar == 0 {
			return nil, io.ErrUnexpectedEOF
		}
		copy(readBuffer[totalRead:], nextBuffer)
		totalRead += uint32(readSoFar)
	}
	return readBuffer, nil
}
