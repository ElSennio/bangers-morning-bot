package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type WikiResponse struct {
	Holidays []WikiItem `json:"holidays"`
	Events   []WikiItem `json:"events"`
	Births   []WikiItem `json:"births"`
}

type WikiItem struct {
	Text string `json:"text"`
	Year int    `json:"year"`
}

var monthsGenitive = [...]string{
	"", "января", "февраля", "марта", "апреля", "мая", "июня",
	"июля", "августа", "сентября", "октября", "ноября", "декабря",
}

var scienceKeywords = []string{
	"нобел", "изобр", "патент", "открыл", "открыт", "учён", "учен",
	"физик", "химик", "математ", "астроном", "биолог", "инженер",
	"космос", "спутник", "компьютер", "интернет", "
