package doctor

import (
	"context"
	"errors"
	"io/fs"
)

func cancelledNotice(cause error) Notice {
	return newNotice(NoticeCancelled, ".", reasonDetail(contextErrorReason(cause)))
}

func contextErrorReason(err error) NoticeReason {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return ReasonDeadlineExceeded
	case errors.Is(err, context.Canceled):
		return ReasonCanceled
	}
	return ReasonOther
}

func fileErrorReason(err error) NoticeReason {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return ReasonPermission
	case errors.Is(err, fs.ErrNotExist):
		return ReasonNotExist
	case errors.Is(err, fs.ErrInvalid):
		return ReasonInvalid
	case errors.Is(err, fs.ErrClosed):
		return ReasonClosed
	}
	return ReasonOther
}
