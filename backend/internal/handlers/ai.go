package handlers

import (
 "bytes"
 "encoding/base64"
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

func (h *AIHandler) Vision(c *gin.Context) {
 c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 6<<20)
 var in struct {
  ImageDataURL string `json:"image_data_url"`
  Question string `json:"question"`
  Device map[string]interface{} `json:"device"`
  APIKey string `json:"api_key"`
  Model string `json:"model"`
 }
 if err:=c.ShouldBindJSON(&in); err!=nil || strings.TrimSpace(in.ImageDataURL)=="" {
  c.JSON(http.StatusBadRequest, gin.H{"error":"image_data_url is required"}); return
 }
 parts:=strings.SplitN(in.ImageDataURL,",",2)
 if len(parts)!=2 { c.JSON(http.StatusBadRequest,gin.H{"error":"invalid image data URL"}); return }
 header:=strings.ToLower(parts[0])
 mime:=""
 switch {
 case strings.HasPrefix(header,"data:image/jpeg;base64"): mime="image/jpeg"
 case strings.HasPrefix(header,"data:image/png;base64"): mime="image/png"
 case strings.HasPrefix(header,"data:image/webp;base64"): mime="image/webp"
 default: c.JSON(http.StatusBadRequest,gin.H{"error":"only JPEG, PNG, or WebP images are supported"}); return
 }
 raw,err:=base64.StdEncoding.DecodeString(parts[1])
 if err!=nil || len(raw)==0 || len(raw)>4*1024*1024 { c.JSON(http.StatusBadRequest,gin.H{"error":"image must be valid and no larger than 4 MB"}); return }
 key:=os.Getenv("OPENROUTER_API_KEY")
 if strings.TrimSpace(in.APIKey)!="" { key=strings.TrimSpace(in.APIKey) }
 if key=="" { c.JSON(http.StatusServiceUnavailable,gin.H{"error":"Masukkan OpenRouter API key pada menu AI Settings."}); return }
 question:=strings.TrimSpace(in.Question)
 if question=="" { question="Analisis foto perangkat IoT ini. Identifikasi board dan komponen yang terlihat, baca tulisan atau label yang terbaca, jelaskan kondisi visual, dan berikan catatan pemeriksaan. Bedakan fakta yang terlihat dari dugaan. Jangan menebak tipe komponen jika tidak cukup jelas." }
 system:="Kamu adalah Felino Vision, asisten inspeksi visual perangkat IoT. Jawab dalam Bahasa Indonesia. Hanya simpulkan hal yang benar-benar terlihat pada gambar; tandai ketidakpastian dan jangan mengarang spesifikasi. Jangan menyimpulkan keamanan rangkaian hanya dari foto. Untuk wiring atau kelistrikan, minta verifikasi datasheet dan pemeriksaan teknisi. Konteks device (JSON): "+mustJSON(in.Device)
 imageURL:="data:"+mime+";base64,"+base64.StdEncoding.EncodeToString(raw)
 content:=[]interface{}{
  map[string]string{"type":"text","text":question},
  map[string]interface{}{"type":"image_url","image_url":map[string]string{"url":imageURL}},
 }
 messages:=[]interface{}{
  map[string]string{"role":"system","content":system},
  map[string]interface{}{"role":"user","content":content},
 }
 model:=strings.TrimSpace(in.Model)
 if model=="" { model=os.Getenv("OPENROUTER_MODEL") }
 if model=="" { model="openai/gpt-4o-mini" }
 payload,_:=json.Marshal(map[string]interface{}{"model":model,"messages":messages,"temperature":0.2})
 req,err:=http.NewRequestWithContext(c.Request.Context(),"POST","https://openrouter.ai/api/v1/chat/completions",bytes.NewReader(payload))
 if err!=nil { c.JSON(http.StatusInternalServerError,gin.H{"error":"could not create AI request"}); return }
 req.Header.Set("Authorization","Bearer "+key)
 req.Header.Set("Content-Type","application/json")
 req.Header.Set("HTTP-Referer",os.Getenv("APP_URL"))
 req.Header.Set("X-Title","Felino IoT Manager")
 resp,err:=h.client.Do(req)
 if err!=nil { c.JSON(http.StatusBadGateway,gin.H{"error":"AI provider request failed"}); return }
 defer resp.Body.Close()
 body,_:=io.ReadAll(io.LimitReader(resp.Body,2<<20))
 if resp.StatusCode<200 || resp.StatusCode>=300 { c.JSON(http.StatusBadGateway,gin.H{"error":"AI provider returned an error","provider_status":resp.StatusCode}); return }
 var out struct { Choices []struct { Message struct { Content string `json:"content"` } `json:"message"` } `json:"choices"` }
 if err:=json.Unmarshal(body,&out); err!=nil || len(out.Choices)==0 { c.JSON(http.StatusBadGateway,gin.H{"error":"invalid AI vision response"}); return }
 c.JSON(http.StatusOK,gin.H{"answer":out.Choices[0].Message.Content,"model":model})
}

func mustJSON(v interface{})string{b,_:=json.Marshal(v);return string(b)}
