BINS := post post_extended post_media post_dummy_item list_posts

.PHONY: build clean

build: $(BINS)

%: cmd/%/main.go
	go build -o $@ ./cmd/$*

clean:
	rm -f $(BINS)
