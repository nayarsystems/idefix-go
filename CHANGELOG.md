# Changelog

All notable changes to the `idefix-go` module will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Named locks of the router: messages, topics and the client methods `LockAcquire`,
  `LockRefresh`, `LockRelease`, `LockGet` and `DomainGetLocks`. They need a router that
  supports them.
- `ErrLockHeld` (213): someone else holds the lock, or it is held with another grant.
