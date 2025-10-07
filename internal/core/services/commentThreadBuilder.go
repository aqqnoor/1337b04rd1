package services

import "1337b04rd/internal/core/domain"

type CommentThread struct {
	Comment domain.Comment
	Replies []*CommentThread
}

func BuildCommentTree(comments []domain.Comment) []*CommentThread {
	commentMap := make(map[int]*CommentThread)
	var roots []*CommentThread

	for _, c := range comments {
		commentMap[c.ID] = &CommentThread{
			Comment: c,
		}
	}

	for _, ct := range commentMap {
		if ct.Comment.ParentCommentID != nil {
			parent, ok := commentMap[*ct.Comment.ParentCommentID]
			if ok {
				parent.Replies = append(parent.Replies, ct)
			}
		} else {
			roots = append(roots, ct)
		}
	}
	return roots
}
