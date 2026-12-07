//go:build !windows

package services

func readHostReading() hostReading { return hostReading{} }
