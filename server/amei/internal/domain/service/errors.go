package service

import (
	apierrors "github.com/limes-cloud/amei/api/errors"
)

func dbError(err error) error {
	if err == nil {
		return nil
	}
	if apierrors.IsInvalidArgument(err) ||
		apierrors.IsUnauthorized(err) ||
		apierrors.IsForbidden(err) ||
		apierrors.IsNotFound(err) ||
		apierrors.IsConflict(err) ||
		apierrors.IsTooManyRequests(err) ||
		apierrors.IsServiceUnavailable(err) {
		return err
	}
	return apierrors.ErrorInternalError("internal error")
}
