package spatial

import "github.com/piyushsatti/chronicler/apps/api/internal/platform/apierr"

var ErrNotFound = apierr.New(apierr.NotFound, "spatial entity not found")
