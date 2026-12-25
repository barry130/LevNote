package session

import "os"

func validateDraftDirectoryPermissions(os.FileInfo) error { return nil }

func verifyDraftFilePermissions(os.FileInfo) error { return nil }

func syncDraftDirectory(string) error { return nil }
