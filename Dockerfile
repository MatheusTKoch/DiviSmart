FROM node:22

WORKDIR /usr/src/app

COPY package.json package-lock.json ./

RUN npm ci --omit=dev \
  && npm cache clean --force

COPY src/server.js ./src/server.js
COPY src/api ./src/api
COPY src/auth ./src/auth
COPY src/scripts ./src/scripts
COPY docker/entrypoint.sh /usr/local/bin/divismart-entrypoint.sh

RUN chmod 755 /usr/local/bin/divismart-entrypoint.sh \
  && mkdir -p /var/lib/divismart \
  && chown -R node:node /usr/src/app /var/lib/divismart

EXPOSE 3001

ENTRYPOINT ["divismart-entrypoint.sh"]
CMD ["node", "src/server.js"]
