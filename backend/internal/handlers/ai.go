package handlers

import (
 "bytes"
 "encoding/json"
 "io"
 "net/http"
 "os"
 "strings"
 "time"
 "github.com/gin-gonic/gin"
)

type AIHandler struct { client *http.Client }
func NewAIHandler()*AIHandler{return &AIHandler{client:&http.Client{Timeout:45*time.Second}}}
func (h *AIHandler) Ask(c *gin.Context){
 key:=os.Getenv("OPENROUTER_API_KEY")
 var in struct{Question string `json:"question"`;Device map[string]interface{} `json:"device"`;History []map[string]string `json:"history"`;APIKey string `json:"api_key"`;Model string `json:"model"`}
 if err:=c.ShouldBindJSON(&in);err!=nil||strings.TrimSpace(in.Question)==""{c.JSON(400,gin.H{"error":"question is required"});return};if strings.TrimSpace(in.APIKey)!=""{key=strings.TrimSpace(in.APIKey)};if key==""{c.JSON(503,gin.H{"error":"Masukkan OpenRouter API key pada menu AI Settings."});return}
 system:="Kamu adalah Felino Device Assistant, asisten teknis IoT yang membantu memahami dan merawat perangkat ESP32/ESP8266. Jawab dalam Bahasa Indonesia, jelas dan praktis. Jangan mengarang nilai sensor atau spesifikasi yang tidak ada. Jika informasi kurang, sebutkan data yang dibutuhkan. Untuk wiring atau kelistrikan, utamakan keselamatan dan sarankan verifikasi datasheet. Konteks device (JSON): "+mustJSON(in.Device)
 messages:=[]map[string]string{{"role":"system","content":system}}
 for _,m:=range in.History{if (m["role"]=="user"||m["role"]=="assistant")&&len(m["content"])<5000{messages=append(messages,m)}}
 messages=append(messages,map[string]string{"role":"user","content":in.Question})
 model:=strings.TrimSpace(in.Model);if model==""{model=os.Getenv("OPENROUTER_MODEL")};if model==""{model="openai/gpt-4o-mini"}
 payload,_:=json.Marshal(map[string]interface{}{"model":model,"messages":messages,"temperature":0.3})
 req,err:=http.NewRequestWithContext(c.Request.Context(),"POST","https://openrouter.ai/api/v1/chat/completions",bytes.NewReader(payload));if err!=nil{c.JSON(500,gin.H{"error":"could not create AI request"});return}
 req.Header.Set("Authorization","Bearer "+key);req.Header.Set("Content-Type","application/json");req.Header.Set("HTTP-Referer",os.Getenv("APP_URL"));req.Header.Set("X-Title","Felino IoT Manager")
 resp,err:=h.client.Do(req);if err!=nil{c.JSON(502,gin.H{"error":"AI provider request failed"});return};defer resp.Body.Close()
 body,_:=io.ReadAll(io.LimitReader(resp.Body,2<<20));if resp.StatusCode<200||resp.StatusCode>=300{c.JSON(502,gin.H{"error":"AI provider returned an error","provider_status":resp.StatusCode});return}
 var out struct{Choices []struct{Message struct{Content string `json:"content"`} `json:"message"`} `json:"choices"`}
 if err:=json.Unmarshal(body,&out);err!=nil||len(out.Choices)==0{c.JSON(502,gin.H{"error":"invalid AI response"});return}
 c.JSON(200,gin.H{"answer":out.Choices[0].Message.Content,"model":model})
}
func mustJSON(v interface{})string{b,_:=json.Marshal(v);return string(b)}
