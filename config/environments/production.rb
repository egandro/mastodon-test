# Override Mastodon's production.rb to disable force_ssl
Rails.application.configure do
  config.force_ssl = false
end
