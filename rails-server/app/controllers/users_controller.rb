class UsersController < ApplicationController
  before_action :set_user, only: [:show, :update, :destroy]

  # GET /users
  def index
    page = params[:page]&.to_i || 1
    limit = params[:limit]&.to_i || 10
    page = 1 if page < 1
    limit = 10 if limit < 1

    offset = (page - 1) * limit
    users = User.order(created_at: :desc).limit(limit).offset(offset)

    render json: users
  end

  # GET /users/:id
  def show
    render json: @user
  end

  # POST /users
  def create
    user = User.new(user_params)

    if user.save
      render json: user, status: :created
    else
      render json: { error: user.errors.full_messages.join(', ') }, status: :bad_request
    end
  end

  # PUT /users/:id
  def update
    if @user.update(user_update_params)
      render json: @user
    else
      render json: { error: @user.errors.full_messages.join(', ') }, status: :bad_request
    end
  end

  # DELETE /users/:id
  def destroy
    @user.destroy
    head :no_content
  end

  private

  def set_user
    @user = User.find(params[:id])
  rescue ActiveRecord::RecordNotFound
    render json: { error: 'User not found' }, status: :not_found
  end

  def user_params
    params.permit(:name, :email, :bio, :metadata)
  end

  def user_update_params
    # Allow partial updates
    params.permit(:name, :email, :bio, :metadata).compact
  end
end
