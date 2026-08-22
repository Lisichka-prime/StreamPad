package api

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/Lisichka-prime/StreamPad/internal/process"
)

type ProcessHandler struct {
	manager *process.Manager
}

func NewProcessHandler(manager *process.Manager) *ProcessHandler {
	return &ProcessHandler{
		manager: manager,
	}
}

func (h *ProcessHandler) GetProcesses(c echo.Context) error {

	processes, err := h.manager.GetProcesses()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, processes)
}

func (h *ProcessHandler) GetApplications(c echo.Context) error {

	list, err := h.manager.GetApplications()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, list)
}

func (h *ProcessHandler) Minimize(c echo.Context) error {

	pid, err := strconv.Atoi(c.Param("pid"))
	if err != nil {
		return c.NoContent(http.StatusBadRequest)
	}

	err = h.manager.Minimize(int32(pid))
	if err != nil {
		return c.String(http.StatusNotFound, err.Error())
	}

	return c.NoContent(http.StatusOK)
}

func (h *ProcessHandler) Restore(c echo.Context) error {

	pid, err := strconv.Atoi(c.Param("pid"))
	if err != nil {
		return c.NoContent(http.StatusBadRequest)
	}

	err = h.manager.Restore(int32(pid))
	if err != nil {
		return c.String(http.StatusNotFound, err.Error())
	}

	return c.NoContent(http.StatusOK)
}

func (h *ProcessHandler) Focus(c echo.Context) error {

	pid, err := strconv.Atoi(c.Param("pid"))
	if err != nil {
		return c.NoContent(http.StatusBadRequest)
	}

	err = h.manager.Focus(int32(pid))
	if err != nil {
		return c.String(http.StatusNotFound, err.Error())
	}

	return c.NoContent(http.StatusOK)
}

func (h *ProcessHandler) Close(c echo.Context) error {

	pid, err := strconv.Atoi(c.Param("pid"))
	if err != nil {
		return c.NoContent(http.StatusBadRequest)
	}

	err = h.manager.Close(int32(pid))
	if err != nil {
		return c.String(http.StatusNotFound, err.Error())
	}

	return c.NoContent(http.StatusOK)
}
