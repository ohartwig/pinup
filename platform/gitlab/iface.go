// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package gitlab

import "github.com/ohartwig/pinup/publish"

var _ publish.Platform = (*Platform)(nil)

var _ publish.ArmWatcher = (*Platform)(nil)

var _ publish.RebaseReader = (*Platform)(nil)
