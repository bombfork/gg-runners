# base image
FROM ubuntu:24.04

#input GitHub runner version argument
ARG RUNNER_VERSION
ENV DEBIAN_FRONTEND=noninteractive

LABEL Author="Thomas N"
LABEL Email="no-reply@bombfork.net"
LABEL GitHub="https://github.com/bombfork"
LABEL BaseImage="ubuntu:24.04"
LABEL RunnerVersion=${RUNNER_VERSION}

# add a non-sudo user
RUN useradd -m docker

# install the packages and dependencies along with jq so we can parse JSON (add additional packages as necessary)
RUN apt-get update -y \
  && apt-get upgrade -y \
  && apt-get install -y --no-install-recommends \
    libicu74 \
    liblttng-ust1 \
    libkrb5-3 \ 
    gpg \
    gpg-agent \
    sudo \
    wget \
    curl \
    ca-certificates \
    git \
    libssl-dev \
    libicu-dev \
    build-essential \
    checkinstall \
    zlib1g \
    zlib1g-dev \
    openssl \
  && apt-get autoremove -y \
  && apt-get clean -y

# cd into the user directory, download and unzip the github actions runner
RUN cd /home/docker && mkdir actions-runner && cd actions-runner \
    && curl -O -L https://github.com/actions/runner/releases/download/v${RUNNER_VERSION}/actions-runner-linux-x64-${RUNNER_VERSION}.tar.gz \
    && tar xzf ./actions-runner-linux-x64-${RUNNER_VERSION}.tar.gz

# install some additional dependencies
RUN chown -R docker ~docker && /home/docker/actions-runner/bin/installdependencies.sh

# install mise and tools
RUN curl https://mise.run | MISE_INSTALL_PATH=/usr/local/bin/mise sh \
  && echo 'eval "$(/usr/local/bin/mise activate bash)"' >> /home/docker/.bashrc
RUN sudo -u docker bash -c "mise use -g python"
RUN sudo -u docker bash -c "mise use -g node"
RUN sudo -u docker bash -c "mise use -g go"
RUN sudo -u docker bash -c "mise use -g gh"
RUN sudo -u docker bash -c "mise use -g rust"
RUN sudo -u docker bash -c "mise use -g uv"
RUN sudo -u docker bash -c "mise use -g yarn"
RUN sudo -u docker bash -c "mise use -g maven"
RUN sudo -u docker bash -c "mise use -g jq"
RUN sudo -u docker bash -c "mise use -g yq"

# add over the entrypoint.sh script
ADD entrypoint.sh entrypoint.sh

# make the script executable
RUN chmod +x entrypoint.sh

# set the user to "docker" so all subsequent commands are run as the docker user
USER docker
