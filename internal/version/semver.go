package version

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var versionRegex = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)

type BumpType string

const (
	BumpPatch BumpType = "patch"
	BumpMinor BumpType = "minor"
	BumpMajor BumpType = "major"
)

type SemVer struct {
	Major int
	Minor int
	Patch int
}

func Parse(version string) (*SemVer, error) {
	if !versionRegex.MatchString(version) {
		return nil, fmt.Errorf("无效的版本号格式: %s，仅支持纯数字版本号格式 vX.Y.Z 或 X.Y.Z，不支持 -beta 等后缀", version)
	}

	version = strings.TrimPrefix(version, "v")
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("无效的版本号格式: %s，应为 major.minor.patch", version)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("解析主版本号失败: %w", err)
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("解析次版本号失败: %w", err)
	}

	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return nil, fmt.Errorf("解析修订号失败: %w", err)
	}

	if major < 0 || minor < 0 || patch < 0 {
		return nil, errors.New("版本号各部分不能为负数")
	}

	return &SemVer{
		Major: major,
		Minor: minor,
		Patch: patch,
	}, nil
}

func (v *SemVer) Bump(bumpType BumpType) error {
	switch bumpType {
	case BumpPatch:
		v.Patch++
	case BumpMinor:
		v.Minor++
		v.Patch = 0
	case BumpMajor:
		v.Major++
		v.Minor = 0
		v.Patch = 0
	default:
		return fmt.Errorf("无效的版本递增类型: %s，应为 patch、minor 或 major", bumpType)
	}
	return nil
}

func (v *SemVer) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

func IsValidBumpType(bumpType string) bool {
	return bumpType == string(BumpPatch) || bumpType == string(BumpMinor) || bumpType == string(BumpMajor)
}
