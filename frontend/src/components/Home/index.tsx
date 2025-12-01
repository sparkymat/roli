import React, { ChangeEvent, useCallback, useState } from 'react';
import {
  ActionIcon,
  Container,
  Flex,
  ScrollArea,
  Text,
  TextInput,
} from '@mantine/core';
import { IconArrowUp } from '@tabler/icons-react';

export const Home = () => {
  const [message, setMessage] = useState<string>('');
  const [messages, setMessages] = useState<string[]>([]);

  const messageChanged = useCallback((evt: ChangeEvent<HTMLInputElement>) => {
    setMessage(evt.target.value);
  }, []);

  const messageKeyPressed = useCallback(
    (evt: React.KeyboardEvent<HTMLInputElement>) => {
      if (evt.keyCode === 13) {
        const updatedMessages = [...messages];
        updatedMessages.push(message);
        setMessage('');
        setMessages(updatedMessages);
      }
    },
    [message, messages],
  );

  return (
    <Container fluid flex={1} p={0}>
      <Flex direction="column" h="100%" gap="lg">
        <Flex
          p="xs"
          flex={1}
          styles={{ root: { border: '1px solid #444444', borderRadius: 8 } }}
        >
          <ScrollArea w="100%" styles={{ content: { height: '100%' } }}>
            <Flex direction="column" h="100%" justify="flex-end" gap="xs">
              {messages.map(s => (
                <Text
                  p="lg"
                  style={{ border: '1px solid #555555', borderRadius: 8 }}
                >
                  {s}
                </Text>
              ))}
            </Flex>
          </ScrollArea>
        </Flex>
        <Flex gap="sm">
          <TextInput
            autoFocus
            flex={1}
            size="lg"
            radius={8}
            rightSection={
              <ActionIcon radius="50%" p={6} size={36} mr="lg">
                <IconArrowUp />
              </ActionIcon>
            }
            value={message}
            onInput={messageChanged}
            onKeyUp={messageKeyPressed}
          />
        </Flex>
      </Flex>
    </Container>
  );
};
