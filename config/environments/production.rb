# Override Mastodon's production.rb to disable force_ssl and reduce logging
Rails.application.configure do
  config.force_ssl = false
  config.log_level = :warn
  config.active_record.logger = nil
end
