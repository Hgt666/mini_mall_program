package utils

import (
	"errors"
	"sync"
	"time"
)

const (
	// 雪花算法位分配
	timestampBit = 41 // 时间戳位数
	machineBit   = 10 // 机器ID位数
	sequenceBit  = 12 // 序列号位数

	// 最大值计算
	maxMachineNum = 1<<machineBit - 1
	maxSequence  = 1<<sequenceBit - 1

	// 时间起始基准：2025-01-01 00:00:00
	epoch = 1735689600000
)

type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	machineID int64
	sequence  int64
}

// NewSnowflake 初始化雪花生成器
// machineId 机器ID 0~1023
func NewSnowflake(machineID int64) (*Snowflake, error) {
	if machineID < 0 || machineID > maxMachineNum {
		return nil, errors.New("machine id out of range 0~1023")
	}
	return &Snowflake{
		timestamp: 0,
		machineID: machineID,
		sequence:  0,
	}, nil
}

// NextID 获取唯一ID
func (s *Snowflake) NextID() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli() - epoch

	// 时间回拨判断
	if now < s.timestamp {
		return 0, errors.New("clock moved backwards, refuse generate id")
	}

	if now == s.timestamp {
		s.sequence++
		// 当前毫秒序列号耗尽，等待下一毫秒
		if s.sequence > maxSequence {
			for now <= s.timestamp {
				now = time.Now().UnixMilli() - epoch
			}
			s.sequence = 0
		}
	} else {
		s.sequence = 0
	}

	s.timestamp = now

	// 位运算拼接ID
	id := (now << (machineBit + sequenceBit)) |
		(s.machineID << sequenceBit) |
		s.sequence

	return id, nil
}

// NextStrID 返回字符串格式ID（订单号直接用）
func (s *Snowflake) NextStrID() (string, error) {
	id, err := s.NextID()
	if err != nil {
		return "", err
	}
	return Int64ToString(id), nil
}

// Int64ToString int64转字符串
func Int64ToString(n int64) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	for n > 0 {
		buf = append(buf, byte(n%10)+'0')
		n /= 10
	}
	// 反转
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}