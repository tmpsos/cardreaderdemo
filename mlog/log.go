package mlog

import (
	"fmt"

	"github.com/gogf/gf/frame/g"
)

type logger struct {
	Name string
}

var (
	Logger = &logger{
		Name: "",
	}
)

func (l *logger) isEnable() (b bool) {
	b = g.Cfg().GetBool("debug.pcdemo", true)
	return
}

func (l *logger) Info(v ...interface{}) {
	if !l.isEnable() {
		return
	}
	format := "%v"
	if l.Name != "" {
		format = fmt.Sprintf("[%s] %s", l.Name, format)
	}
	g.Log().Infof(format, v...)
}

func (l *logger) Infof(format string, v ...interface{}) {
	if !l.isEnable() {
		return
	}
	if l.Name != "" {
		format = fmt.Sprintf("[%s] %s", l.Name, format)
	}
	g.Log().Infof(format, v...)
}

func (l *logger) Warnf(format string, v ...interface{}) {
	if !l.isEnable() {
		return
	}
	if l.Name != "" {
		format = fmt.Sprintf("[%s] %s", l.Name, format)
	}
	g.Log().Warningf(format, v...)
}

func (l *logger) Errorf(format string, v ...interface{}) {
	if !l.isEnable() {
		return
	}
	if l.Name != "" {
		format = fmt.Sprintf("[%s] %s", l.Name, format)
	}
	g.Log().Errorf(format, v...)
}

func (l *logger) Debugf(format string, v ...interface{}) {
	if !l.isEnable() {
		return
	}
	if l.Name != "" {
		format = fmt.Sprintf("[%s] %s", l.Name, format)
	}
	g.Log().Debugf(format, v...)
}
