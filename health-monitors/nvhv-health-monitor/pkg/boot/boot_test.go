// Copyright (c) 2026, NVIDIA CORPORATION.  All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package boot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIDAndTime(t *testing.T) {
	dir := t.TempDir()
	id, stat := filepath.Join(dir, "boot_id"), filepath.Join(dir, "stat")

	require.NoError(t, os.WriteFile(id, []byte("3f1e\n"), 0o600))
	require.NoError(t, os.WriteFile(stat, []byte("cpu  1 2 3\nbtime 1700000000\nprocesses 5\n"), 0o600))

	got, err := ID(id)
	require.NoError(t, err)
	assert.Equal(t, "3f1e", got)

	started, err := Time(stat)
	require.NoError(t, err)
	assert.Equal(t, time.Unix(1_700_000_000, 0), started)

	require.NoError(t, os.WriteFile(id, []byte("\n"), 0o600))
	_, err = ID(id)
	assert.ErrorContains(t, err, "empty")

	require.NoError(t, os.WriteFile(stat, []byte("cpu  1 2 3\n"), 0o600))
	_, err = Time(stat)
	assert.ErrorContains(t, err, "no btime")
}
