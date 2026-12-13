package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/auth"
	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/store"
)

type API struct {
	store store.Store
	auth  *auth.Service
}

func NewRouter(data store.Store, authService *auth.Service) *gin.Engine {
	api := &API{store: data, auth: authService}
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok", "storage": data.Name()}) })
	router.GET("/health/db", func(c *gin.Context) {
		if err := data.Health(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "database": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "connected"})
	})
	v1 := router.Group("/api")
	v1.POST("/auth/register", api.register)
	v1.POST("/auth/login", api.login)
	v1.GET("/topics", api.listTopics)
	v1.GET("/topics/:topicID", api.getTopic)
	v1.GET("/topics/:topicID/posts", api.listPosts)
	v1.GET("/posts/:postID", api.getPost)
	v1.GET("/posts/:postID/comments", api.listComments)
	protected := v1.Group("")
	protected.Use(api.requireAuth())
	protected.POST("/topics", api.createTopic)
	protected.PATCH("/topics/:topicID", api.updateTopic)
	protected.DELETE("/topics/:topicID", api.deleteTopic)
	protected.POST("/topics/:topicID/posts", api.createPost)
	protected.PATCH("/posts/:postID", api.updatePost)
	protected.DELETE("/posts/:postID", api.deletePost)
	protected.POST("/posts/:postID/comments", api.createComment)
	protected.PATCH("/comments/:commentID", api.updateComment)
	protected.DELETE("/comments/:commentID", api.deleteComment)
	return router
}

type credentials struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}
type topicInput struct {
	Name        string `json:"name" binding:"required,max=100"`
	Description string `json:"description" binding:"max=2000"`
}
type postInput struct {
	Title             string  `json:"title" binding:"required,max=200"`
	Content           string  `json:"content" binding:"required"`
	Faculty           string  `json:"faculty" binding:"required,max=50"`
	PartnerUniversity *string `json:"partner_university"`
}
type commentInput struct {
	Content string `json:"content" binding:"required"`
}

func (a *API) register(c *gin.Context) {
	var input credentials
	if !bind(c, &input) {
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	if len(input.Username) < 3 {
		fail(c, http.StatusBadRequest, "username must contain at least 3 non-space characters")
		return
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		internalError(c)
		return
	}
	user, err := a.store.CreateUser(input.Username, hash)
	if errors.Is(err, store.ErrConflict) {
		fail(c, http.StatusConflict, "username already exists")
		return
	}
	if err != nil {
		handleStoreError(c, err)
		return
	}
	token, err := a.auth.Issue(user.ID)
	if err != nil {
		internalError(c)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user, "token": token})
}

func (a *API) login(c *gin.Context) {
	var input credentials
	if !bind(c, &input) {
		return
	}
	user, err := a.store.UserByUsername(strings.TrimSpace(input.Username))
	if err != nil || auth.CheckPassword(user.PasswordHash, input.Password) != nil {
		fail(c, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, err := a.auth.Issue(user.ID)
	if err != nil {
		internalError(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user, "token": token})
}

func (a *API) listTopics(c *gin.Context) {
	topics, err := a.store.ListTopics()
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"topics": topics})
}
func (a *API) getTopic(c *gin.Context) {
	id, ok := paramID(c, "topicID")
	if !ok {
		return
	}
	topic, err := a.store.Topic(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, topic)
}
func (a *API) createTopic(c *gin.Context) {
	var input topicInput
	if !bind(c, &input) {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		fail(c, http.StatusBadRequest, "topic name is required")
		return
	}
	topic, err := a.store.CreateTopic(userID(c), input.Name, strings.TrimSpace(input.Description))
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, topic)
}
func (a *API) updateTopic(c *gin.Context) {
	id, ok := paramID(c, "topicID")
	if !ok {
		return
	}
	var input topicInput
	if !bind(c, &input) {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		fail(c, http.StatusBadRequest, "topic name is required")
		return
	}
	topic, err := a.store.UpdateTopic(id, userID(c), input.Name, strings.TrimSpace(input.Description))
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, topic)
}
func (a *API) deleteTopic(c *gin.Context) {
	id, ok := paramID(c, "topicID")
	if !ok {
		return
	}
	if err := a.store.DeleteTopic(id, userID(c)); err != nil {
		handleStoreError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) listPosts(c *gin.Context) {
	topicID, ok := paramID(c, "topicID")
	if !ok {
		return
	}
	posts, err := a.store.ListPosts(topicID, strings.TrimSpace(c.Query("faculty")), strings.TrimSpace(c.Query("partner_university")))
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}
func (a *API) getPost(c *gin.Context) {
	id, ok := paramID(c, "postID")
	if !ok {
		return
	}
	post, err := a.store.Post(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, post)
}
func (a *API) createPost(c *gin.Context) {
	topicID, ok := paramID(c, "topicID")
	if !ok {
		return
	}
	var input postInput
	if !bind(c, &input) {
		return
	}
	normalisePostInput(&input)
	if input.Title == "" || input.Content == "" || input.Faculty == "" {
		fail(c, http.StatusBadRequest, "title, content, and faculty are required")
		return
	}
	post, err := a.store.CreatePost(userID(c), topicID, input.Title, input.Content, input.Faculty, input.PartnerUniversity)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, post)
}
func (a *API) updatePost(c *gin.Context) {
	id, ok := paramID(c, "postID")
	if !ok {
		return
	}
	var input postInput
	if !bind(c, &input) {
		return
	}
	normalisePostInput(&input)
	if input.Title == "" || input.Content == "" || input.Faculty == "" {
		fail(c, http.StatusBadRequest, "title, content, and faculty are required")
		return
	}
	post, err := a.store.UpdatePost(id, userID(c), input.Title, input.Content, input.Faculty, input.PartnerUniversity)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, post)
}
func (a *API) deletePost(c *gin.Context) {
	id, ok := paramID(c, "postID")
	if !ok {
		return
	}
	if err := a.store.DeletePost(id, userID(c)); err != nil {
		handleStoreError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) listComments(c *gin.Context) {
	id, ok := paramID(c, "postID")
	if !ok {
		return
	}
	comments, err := a.store.ListComments(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"comments": comments})
}
func (a *API) createComment(c *gin.Context) {
	postID, ok := paramID(c, "postID")
	if !ok {
		return
	}
	var input commentInput
	if !bind(c, &input) {
		return
	}
	input.Content = strings.TrimSpace(input.Content)
	if input.Content == "" {
		fail(c, http.StatusBadRequest, "comment content is required")
		return
	}
	comment, err := a.store.CreateComment(userID(c), postID, input.Content)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, comment)
}
func (a *API) updateComment(c *gin.Context) {
	id, ok := paramID(c, "commentID")
	if !ok {
		return
	}
	var input commentInput
	if !bind(c, &input) {
		return
	}
	input.Content = strings.TrimSpace(input.Content)
	if input.Content == "" {
		fail(c, http.StatusBadRequest, "comment content is required")
		return
	}
	comment, err := a.store.UpdateComment(id, userID(c), input.Content)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, comment)
}
func (a *API) deleteComment(c *gin.Context) {
	id, ok := paramID(c, "commentID")
	if !ok {
		return
	}
	if err := a.store.DeleteComment(id, userID(c)); err != nil {
		handleStoreError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) requireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			fail(c, http.StatusUnauthorized, "missing or invalid bearer token")
			c.Abort()
			return
		}
		id, err := a.auth.Parse(parts[1])
		if err != nil {
			fail(c, http.StatusUnauthorized, "missing or invalid bearer token")
			c.Abort()
			return
		}
		// Downstream handlers use this trusted ID for ownership checks.
		c.Set("userID", id)
		c.Next()
	}
}

func bind(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}
func fail(c *gin.Context, status int, message string) { c.JSON(status, gin.H{"error": message}) }
func internalError(c *gin.Context)                    { fail(c, http.StatusInternalServerError, "internal server error") }
func userID(c *gin.Context) uint64                    { return c.MustGet("userID").(uint64) }
func paramID(c *gin.Context, name string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		fail(c, http.StatusBadRequest, "invalid resource id")
		return 0, false
	}
	return id, true
}
func normalisePostInput(input *postInput) {
	input.Title, input.Content, input.Faculty = strings.TrimSpace(input.Title), strings.TrimSpace(input.Content), strings.ToUpper(strings.TrimSpace(input.Faculty))
	if input.PartnerUniversity != nil {
		value := strings.TrimSpace(*input.PartnerUniversity)
		if value == "" {
			input.PartnerUniversity = nil
		} else {
			input.PartnerUniversity = &value
		}
	}
}
func handleStoreError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, store.ErrForbidden):
		fail(c, http.StatusForbidden, err.Error())
	case errors.Is(err, store.ErrConflict), errors.Is(err, store.ErrTopicNotEmpty):
		fail(c, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrInvalidTopic), errors.Is(err, store.ErrInvalidPost):
		fail(c, http.StatusNotFound, err.Error())
	default:
		internalError(c)
	}
}
