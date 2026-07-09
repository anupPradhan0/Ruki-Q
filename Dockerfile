FROM node:20-alpine
WORKDIR /app

# Install deps first so they cache across code-only changes.
COPY package.json ./
RUN npm install

COPY . .

EXPOSE 8085
CMD ["npm", "run", "dev"]
