package main

import (
	//"go/doc/comment"
	"fmt"
	"net/http"

	//"reflect"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Comment struct {
	ID    int
	Text  string
	Likes []User
}

type User struct {
	ID       int    `json:"id"`
	NickName string `json:"nickname"`
}

type Post struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Text     string `json:"text"`
	Comments []Comment
	Likes    []User
}

var posts = []Post{
	{ID: 1, Title: "Vacation", Text: "Relax man",
		Comments: []Comment{
			{ID: 1, Text: "Кайф"},
			{ID: 2, Text: "Отдыхай братишка"},
		},
		Likes: []User{
			{ID: 1, NickName: "Rasul"},
			{ID: 2, NickName: "Khalid"},
		},
	},

	{ID: 2, Title: "Sport", Text: "Just do it",
		Comments: []Comment{
			{ID: 1, Text: "Лучший"},
			{ID: 2, Text: "Че за мешок"},
		},
		Likes: []User{
			{ID: 1, NickName: "Rasul"},
		},
	},

	{ID: 3, Title: "Work", Text: "Make money bro",
		Comments: []Comment{
			{ID: 1, Text: "Кто не работает"},
			{ID: 2, Text: "Работа не волк"},
		}},
}

type UpdatePost struct {
	Text  *string `json:"text"`
	Title *string `json:"title"`
}

type UpdateComment struct {
	ID   *int
	Text *string
}

type MessengerUser struct {
	ID    int
	Chats []Chat
}

var users = []MessengerUser{
	{ID: 1,
		Chats: []Chat{
			{
				ChatID:      1,
				ContactName: "RASUL",
				Messages: []Message{
					{
						MessID: 1,
						Text:   "Salam bro",
					},
					{
						MessID: 2,
						Text:   "Are you ok?",
					},
				},
			},
			{
				ChatID:      2,
				ContactName: "MUHAMMAD",
				Messages: []Message{
					{
						MessID: 1,
						Text:   "Hello",
					},
					{
						MessID: 2,
						Text:   "How are you",
					},
				},
			},
		},
	},
	{ID: 2,
		Chats: []Chat{
			{
				ChatID:      1,
				ContactName: "HALID",
				Messages: []Message{
					{
						MessID: 1,
						Text:   "Hi",
					},
					{
						MessID: 2,
						Text:   "You're the best",
					},
				},
			},
			{
				ChatID:      2,
				ContactName: "RAMZAN",
				Messages: []Message{
					{
						MessID: 1,
						Text:   "You're unique",
					},
					{
						MessID: 2,
						Text:   "You're unique",
					},
				},
			},
		},
	},
}

type Chat struct {
	ChatID      int
	ContactName string
	Messages    []Message
}
type Message struct {
	MessID int
	Text   string
}
type ChatFromRequest struct {
	ContactName string `json:"name"`
	Text        string `json:"text"`
}

func main() {

	r := gin.Default()
	//ВЫВОД ПОСТОВ
	r.GET("/posts", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"posts": posts,
		})
	})

	r.DELETE("users/:id/chats/:chatID", func(ctx *gin.Context) {
		userIDStr := ctx.Param("id")
		chatIDStr := ctx.Param("chatID")

		userId, err := strconv.Atoi(userIDStr)
		chatID, err2 := strconv.Atoi(chatIDStr)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err,
			})
		}
		if err2 != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err2,
			})
		}
		var userIndex int = -1

		for i := range users {
			if users[i].ID == userId {
				userIndex = i
				break
			}
		}
		if userIndex == -1 {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "user not found",
			})
			return
		}

		var chatIndex int = -1

		for i := range users[userIndex].Chats {
			if users[userIndex].Chats[i].ChatID == chatID {
				chatIndex = i
				break
			}
		}

		if chatIndex == -1 {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "chat not found",
			})
			return
		}

		users[userIndex].Chats = append(users[userIndex].Chats[:chatIndex], users[userIndex].Chats[chatIndex+1:]...)
		ctx.JSON(http.StatusOK, gin.H{
			"message":  "succes",
			"Проверка": users[userIndex], // должен удалять чат с Халидом и выводить только чат с RAMZAN

		})

	})

	r.DELETE("/users/:id/chats/:chatID/messages/:messageID", func(ctx *gin.Context) {
		userIDStr := ctx.Param("id")
		chatIDStr := ctx.Param("chatID")
		messageIDStr := ctx.Param("messageID")
		UserId, err := strconv.Atoi(userIDStr)
		ChatId, err2 := strconv.Atoi(chatIDStr)
		messageID, err3 := strconv.Atoi(messageIDStr)
		if err != nil {
			ctx.JSON(404, gin.H{
				"message": "INCORRECT ID FORMAT",
			})
			return
		}
		if err2 != nil {
			ctx.JSON(404, gin.H{
				"message": "INCORRECT ID FORMAT",
			})
			return
		}
		if err3 != nil {
			ctx.JSON(404, gin.H{
				"message": "INCORRECT ID FORMAT",
			})
			return
		}

		for i := range users {
			if users[i].ID == UserId {
				for j := range users[i].Chats {
					if users[i].Chats[j].ChatID == ChatId {
						for m := range users[i].Chats[j].Messages {
							if users[i].Chats[j].Messages[m].MessID == messageID {
								users[i].Chats[j].Messages = append(users[i].Chats[j].Messages[:m], users[i].Chats[j].Messages[m+1:]...)
								ctx.JSON(http.StatusOK, gin.H{
									"message":  "Удалено",
									"Проверка": users[i].Chats[j].Messages,
								})
							}
						}
					}
				}
			}
		}

	})

	////отправка сообщения
	//// C созданием нового чата
	r.POST("/users/:id/messages", func(ctx *gin.Context) {
		idStr := ctx.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			ctx.JSON(404, gin.H{
				"message": "INCORRECT ID FORMAT",
			})
			return
		}

		var newChat ChatFromRequest

		if err := ctx.ShouldBind(&newChat); err != nil {
			ctx.JSON(404, gin.H{
				"message": "Неверные данные",
			})
			return
		}

		for i, user := range users {
			var updatedUser MessengerUser
			if user.ID == id {
				if newChat.Text == "" {
					ctx.JSON(404, gin.H{
						"message": "Сообщение пусто",
					})
					return
				}
				if newChat.ContactName == "" {
					ctx.JSON(404, gin.H{
						"message": "Нет имени отправителя",
					})
					return
				}
				newMessage := []Message{
					{
						MessID: 1,
						Text:   newChat.Text,
					},
				}
				newChat := Chat{
					ChatID:      len(users[i].Chats) + 1,
					ContactName: newChat.ContactName,
					Messages:    newMessage,
				}
				users[i].Chats = append(users[i].Chats, newChat)
				updatedUser = users[i]
				ctx.JSON(http.StatusOK, gin.H{
					"status":  "Success",
					"updated": updatedUser,
				})

				return

			}
		}
		//return

		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "NOT FOUND",
		})
	})

	r.POST("/posts", func(ctx *gin.Context) {
		var NewPost Post
		if err := ctx.ShouldBind(&NewPost); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		NewPost.ID = len(posts) + 1
		posts = append(posts, NewPost)
		ctx.JSON(http.StatusOK, NewPost)
	})

	r.DELETE("/posts/:id", func(ctx *gin.Context) {
		idDelete := ctx.Param("id")

		idDel, err := strconv.Atoi(idDelete)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "Неверный формат ID",
			})
			return
		}

		for i, post := range posts {
			if post.ID == idDel {
				posts = append(posts[:i], posts[i+1:]...)
				ctx.JSON(http.StatusOK, gin.H{
					"message": "Пост успешно удален",
				})
				return
			}
		}

		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Не удалось найти",
		})
	})

	r.PATCH("posts/:id", func(ctx *gin.Context) {
		idUpd := ctx.Param("id")

		id, err := strconv.Atoi(idUpd)
		if err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "Неверный формат ID",
			})
		}
		var input UpdatePost
		ctx.ShouldBind(&input)
		for i, post := range posts {
			if post.ID == id {
				if input.Text != nil {
					posts[i].Text = *input.Text
				}
				if input.Title != nil {
					posts[i].Title = *input.Title
				}

			}
			ctx.JSON(http.StatusOK, posts[i])
		}

	})

	r.GET("/posts/:id/comments", func(ctx *gin.Context) {
		idGet := ctx.Param("id")

		id, err := strconv.Atoi(idGet)
		if err != nil {
			ctx.JSON(404, gin.H{
				"message": "Неверный формат ID",
			})
			return
		}

		for i, p := range posts {
			if p.ID == id {
				ctx.JSON(http.StatusOK, gin.H{
					"comments": posts[i].Comments,
				})
				return
			}

		}

		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Нет такого поста",
		})

	})

	r.DELETE("/posts/:id/comments/:commentId", func(ctx *gin.Context) {

		postID := ctx.Param("id")
		commentID := ctx.Param("commentId")
		fmt.Println(postID, commentID)

		postIdInt, err := strconv.Atoi(postID)
		commIdInt, err2 := strconv.Atoi(commentID)
		fmt.Println(postIdInt, commIdInt)

		if err != nil {
			ctx.JSON(404, gin.H{
				"message": "Неверный формат ID",
			})
			return
		}
		if err2 != nil {
			ctx.JSON(404, gin.H{
				"message": "Неверный формат ID",
			})
			return
		}

		for i, r := range posts {
			if r.ID == postIdInt {
				for j, c := range posts[i].Comments {
					if c.ID == commIdInt {
						posts[i].Comments = append(posts[i].Comments[:j], posts[i].Comments[j+1:]...)
						ctx.JSON(http.StatusOK, gin.H{
							"message": "Комментарий удален",
						})
						return
					}

				}

			}
		}
		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Не найдено",
		})
	})

	r.PATCH("/posts/:id/comments/:commentId", func(ctx *gin.Context) {
		postID := ctx.Param("id")
		commentID := ctx.Param("commentId")

		postIdInt, err := strconv.Atoi(postID)
		commIdInt, err2 := strconv.Atoi(commentID)

		if err != nil {
			ctx.JSON(404, gin.H{
				"message": "Неверный формат ID",
			})
			return
		}
		if err2 != nil {
			ctx.JSON(404, gin.H{
				"message": "Неверный формат ID",
			})
			return
		}

		var comUpd UpdateComment

		if err := ctx.ShouldBind(&comUpd); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if comUpd.Text != nil {
			for i, p := range posts {
				if p.ID == postIdInt {
					for j := range posts[i].Comments {
						if posts[i].Comments[j].ID == commIdInt {
							if comUpd.ID != nil {
								posts[i].Comments[j].ID = commIdInt
							}
							if comUpd.Text != nil {
								posts[i].Comments[j].Text = *comUpd.Text
							}

							ctx.JSON(http.StatusOK, gin.H{
								"updateCommentID":   posts[i].Comments[j].ID,
								"updateCommenttext": posts[i].Comments[j].Text,
							})
							return

						}
					}
				}
			}
		}

		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Не найдено",
		})

	})

	r.POST("/posts/:id/like", func(ctx *gin.Context) {
		idLike := ctx.Param("id")
		//likeUserID := ctx.Param("likeID")

		id, err := strconv.Atoi(idLike)
		//likedID, err2 := strconv.Atoi(likeUserID)

		if err != nil {
			ctx.JSON(404, gin.H{
				"message": "Неверный формат ID",
			})
		}
		

		var userNewLike User
		ctx.ShouldBind(&userNewLike)
		if userNewLike.ID == 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "User ID is required",
			})
			return
		}

		for i := range posts {
			if posts[i].ID == id {
				for _, like := range posts[i].Likes {
					if like.ID == userNewLike.ID {
						ctx.JSON(http.StatusConflict, gin.H{"message": "Вы уже поставили лайк"})
						return
					}
					
				}
				
				posts[i].Likes = append(posts[i].Likes, userNewLike)
				ctx.JSON(http.StatusOK, gin.H{
				"Проверка наличия": posts[i].Likes,
				
				
			})
			return
			}
		}

		

		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Не найдено",
		})

	})

	r.Run(":8000")

}
